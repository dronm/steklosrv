#!/usr/bin/env bash

set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd -- "${SCRIPT_DIR}/.." && pwd)"
ENV_FILE="${SCRIPT_DIR}/.env"

DEPLOY_BACKEND=true
DEPLOY_FRONTEND=true
RUN_MIGRATIONS=true

usage() {
	cat <<'EOF'
Usage:
  ./deploy/deploy.sh
  ./deploy/deploy.sh --backend-only
  ./deploy/deploy.sh --frontend-only
  ./deploy/deploy.sh --skip-migrations

Options:
  --backend-only       Deploy backend and run migrations.
  --frontend-only      Deploy frontend only.
  --skip-migrations    Deploy backend and frontend without migrations.
EOF
}

while [[ $# -gt 0 ]]; do
	case "$1" in
		--backend-only)
			DEPLOY_FRONTEND=false
			shift
			;;
		--frontend-only)
			DEPLOY_BACKEND=false
			RUN_MIGRATIONS=false
			shift
			;;
		--skip-migrations)
			RUN_MIGRATIONS=false
			shift
			;;
		--help|-h)
			usage
			exit 0
			;;
		*)
			echo "[ERROR] Unknown option: $1" >&2
			usage
			exit 1
			;;
	esac
done

if [[ ! -f "$ENV_FILE" ]]; then
	echo "[ERROR] Deployment configuration not found: $ENV_FILE" >&2
	exit 1
fi

# deploy/.env is a Bash configuration file because HOSTS is an array.
# shellcheck disable=SC1090
source "$ENV_FILE"

REMOTE_SUDO="${REMOTE_SUDO:-sudo -n}"
BACKEND_BUILD_TARGET="${BACKEND_BUILD_TARGET:-prod}"
RECORD_DEPLOY_UPDATE="${RECORD_DEPLOY_UPDATE:-true}"
DEPLOY_UPDATES_TABLE="${DEPLOY_UPDATES_TABLE:-deploy_updates}"

LOCAL_BACKEND_BINARY="${LOCAL_BACKEND_BINARY:-${APP_NAME}}"

CLIENT_DIR="${CLIENT_DIR:-client}"
CLIENT_DIST_DIR="${CLIENT_DIST_DIR:-client/dist}"
MIGRATIONS_DIR="${MIGRATIONS_DIR:-migrations}"

resolve_local_path() {
	local path="$1"

	if [[ "$path" = /* ]]; then
		printf '%s\n' "$path"
	else
		printf '%s\n' "${PROJECT_ROOT}/${path}"
	fi
}

LOCAL_BACKEND_BINARY="$(resolve_local_path "$LOCAL_BACKEND_BINARY")"
CLIENT_DIR="$(resolve_local_path "$CLIENT_DIR")"
CLIENT_DIST_DIR="$(resolve_local_path "$CLIENT_DIST_DIR")"
MIGRATIONS_DIR="$(resolve_local_path "$MIGRATIONS_DIR")"

required_variables=(
	APP_NAME
	SERVICE_NAME
	MASTER_HOST
	REMOTE_BACKEND_PATH
	REMOTE_CLIENT_DIR
	REMOTE_MIGRATIONS_DIR
	DB_CONN
)

for variable_name in "${required_variables[@]}"; do
	if [[ -z "${!variable_name:-}" ]]; then
		echo "[ERROR] Required variable is empty: ${variable_name}" >&2
		exit 1
	fi
done

if ! declare -p HOSTS >/dev/null 2>&1; then
	echo "[ERROR] HOSTS must be declared as a Bash array in deploy/.env." >&2
	exit 1
fi

if [[ ${#HOSTS[@]} -eq 0 ]]; then
	echo "[ERROR] HOSTS must contain at least one server." >&2
	exit 1
fi

master_found=false

for host in "${HOSTS[@]}"; do
	if [[ "$host" == "$MASTER_HOST" ]]; then
		master_found=true
		break
	fi
done

if [[ "$master_found" != true ]]; then
	echo "[ERROR] MASTER_HOST must also be present in HOSTS." >&2
	exit 1
fi

for remote_path in \
	"$REMOTE_BACKEND_PATH" \
	"$REMOTE_CLIENT_DIR" \
	"$REMOTE_MIGRATIONS_DIR"
do
	if [[ "$remote_path" =~ [[:space:]] ]]; then
		echo "[ERROR] Remote paths must not contain whitespace: $remote_path" >&2
		exit 1
	fi

	if [[ "$remote_path" != /* ]]; then
		echo "[ERROR] Remote paths must be absolute: $remote_path" >&2
		exit 1
	fi
done

for command_name in ssh rsync base64; do
	if ! command -v "$command_name" >/dev/null 2>&1; then
		echo "[ERROR] Required command is not installed: $command_name" >&2
		exit 1
	fi
done

if [[ "$DEPLOY_BACKEND" == true ]] &&
	! command -v make >/dev/null 2>&1; then
	echo "[ERROR] Required command is not installed: make" >&2
	exit 1
fi

if [[ "$DEPLOY_FRONTEND" == true ]] &&
	! command -v npm >/dev/null 2>&1; then
	echo "[ERROR] Required command is not installed: npm" >&2
	exit 1
fi

if [[ "$DEPLOY_FRONTEND" == true && ! -d "$CLIENT_DIR" ]]; then
	echo "[ERROR] Client directory not found: $CLIENT_DIR" >&2
	exit 1
fi

if [[ "$RUN_MIGRATIONS" == true && ! -d "$MIGRATIONS_DIR" ]]; then
	echo "[ERROR] Migrations directory not found: $MIGRATIONS_DIR" >&2
	exit 1
fi

STOPPED_HOSTS=()

restart_stopped_services() {
	local exit_code=$?

	if [[ ${#STOPPED_HOSTS[@]} -gt 0 ]]; then
		echo "[WARNING] Deployment interrupted. Restarting stopped services..." >&2

		set +e

		for host in "${STOPPED_HOSTS[@]}"; do
			echo "[INFO] Starting ${SERVICE_NAME} on ${host}..."
			ssh "$host" \
				"${REMOTE_SUDO} systemctl start '${SERVICE_NAME}'"
		done

		set -e
	fi

	return "$exit_code"
}

trap restart_stopped_services EXIT

if [[ "$DEPLOY_BACKEND" == true ]]; then
	echo "[INFO] Building backend..."
	make -C "$PROJECT_ROOT" "$BACKEND_BUILD_TARGET"

	if [[ ! -f "$LOCAL_BACKEND_BINARY" ]]; then
		echo "[ERROR] Backend binary was not created:" >&2
		echo "        $LOCAL_BACKEND_BINARY" >&2
		exit 1
	fi

	if [[ ! -x "$LOCAL_BACKEND_BINARY" ]]; then
		echo "[INFO] Making backend binary executable..."
		chmod +x "$LOCAL_BACKEND_BINARY"
	fi

	echo "[INFO] Backend build completed: $LOCAL_BACKEND_BINARY"
fi

if [[ "$DEPLOY_FRONTEND" == true ]]; then
	echo "[INFO] Building frontend..."
	(
		cd "$CLIENT_DIR"
		npm run build
	)

	if [[ ! -d "$CLIENT_DIST_DIR" ]]; then
		echo "[ERROR] Frontend dist directory was not created:" >&2
		echo "        $CLIENT_DIST_DIR" >&2
		exit 1
	fi

	echo "[INFO] Frontend build completed: $CLIENT_DIST_DIR"
fi

if [[ "$DEPLOY_BACKEND" == true ]]; then
	for host in "${HOSTS[@]}"; do
		echo "[INFO] Stopping ${SERVICE_NAME} on ${host}..."

		ssh "$host" \
			"${REMOTE_SUDO} systemctl stop '${SERVICE_NAME}'"

		STOPPED_HOSTS+=("$host")
	done
fi

REMOTE_BACKEND_DIR="$(dirname -- "$REMOTE_BACKEND_PATH")"

for host in "${HOSTS[@]}"; do
	echo "[INFO] Preparing remote directories on ${host}..."

	ssh "$host" \
		"mkdir -p \
			'${REMOTE_BACKEND_DIR}' \
			'${REMOTE_CLIENT_DIR}' \
			'${REMOTE_MIGRATIONS_DIR}'"

	if [[ "$DEPLOY_BACKEND" == true ]]; then
		echo "[INFO] Copying backend to ${host}:${REMOTE_BACKEND_PATH}..."

		rsync \
			-az \
			--chmod=F755 \
			"$LOCAL_BACKEND_BINARY" \
			"${host}:${REMOTE_BACKEND_PATH}"
	fi

	if [[ "$DEPLOY_FRONTEND" == true ]]; then
		echo "[INFO] Copying frontend to ${host}:${REMOTE_CLIENT_DIR}..."

		rsync \
			-az \
			--delete \
			"${CLIENT_DIST_DIR}/" \
			"${host}:${REMOTE_CLIENT_DIR}/"
	fi

	if [[ "$RUN_MIGRATIONS" == true ]]; then
		echo "[INFO] Copying migrations to ${host}:${REMOTE_MIGRATIONS_DIR}..."

		rsync \
			-az \
			"${MIGRATIONS_DIR}/" \
			"${host}:${REMOTE_MIGRATIONS_DIR}/"
	fi
done

run_database_update() {
	local db_conn_base64
	local migrations_dir_base64
	local table_base64

	db_conn_base64="$(
		printf '%s' "$DB_CONN" |
			base64 |
			tr -d '\n'
	)"

	migrations_dir_base64="$(
		printf '%s' "$REMOTE_MIGRATIONS_DIR" |
			base64 |
			tr -d '\n'
	)"

	table_base64="$(
		printf '%s' "$DEPLOY_UPDATES_TABLE" |
			base64 |
			tr -d '\n'
	)"

	echo "[INFO] Running database deployment operations on ${MASTER_HOST}..."

	ssh "$MASTER_HOST" \
		"DB_CONN_BASE64='${db_conn_base64}' \
		MIGRATIONS_DIR_BASE64='${migrations_dir_base64}' \
		DEPLOY_UPDATES_TABLE_BASE64='${table_base64}' \
		RUN_MIGRATIONS='${RUN_MIGRATIONS}' \
		RECORD_DEPLOY_UPDATE='${RECORD_DEPLOY_UPDATE}' \
		bash -s" <<'REMOTE_SCRIPT'
set -Eeuo pipefail

decode_base64() {
	printf '%s' "$1" | base64 --decode
}

DB_CONN="$(decode_base64 "$DB_CONN_BASE64")"
MIGRATIONS_DIR="$(decode_base64 "$MIGRATIONS_DIR_BASE64")"
DEPLOY_UPDATES_TABLE="$(decode_base64 "$DEPLOY_UPDATES_TABLE_BASE64")"

if [[ "$RUN_MIGRATIONS" == true ]]; then
	if ! command -v migrate >/dev/null 2>&1; then
		echo "[ERROR] migrate is not installed on the master server." >&2
		exit 1
	fi

	echo "[INFO] Applying database migrations..."

	migrate \
		-path "$MIGRATIONS_DIR" \
		-database "$DB_CONN" \
		up
fi

if [[ "$RECORD_DEPLOY_UPDATE" == true ]]; then
	if ! command -v psql >/dev/null 2>&1; then
		echo "[ERROR] psql is not installed on the master server." >&2
		exit 1
	fi

	if [[ ! "$DEPLOY_UPDATES_TABLE" =~ ^[a-zA-Z_][a-zA-Z0-9_]*(\.[a-zA-Z_][a-zA-Z0-9_]*)?$ ]]; then
		echo "[ERROR] Invalid deploy updates table name." >&2
		exit 1
	fi

	echo "[INFO] Recording deployment..."

	psql \
		"$DB_CONN" \
		-v ON_ERROR_STOP=1 \
		-c "INSERT INTO ${DEPLOY_UPDATES_TABLE} DEFAULT VALUES;"
fi
REMOTE_SCRIPT
}

if [[ "$RUN_MIGRATIONS" == true ||
	"$RECORD_DEPLOY_UPDATE" == true ]]; then
	run_database_update
fi

if [[ "$DEPLOY_BACKEND" == true ]]; then
	for host in "${HOSTS[@]}"; do
		echo "[INFO] Starting ${SERVICE_NAME} on ${host}..."

		ssh "$host" \
			"${REMOTE_SUDO} systemctl start '${SERVICE_NAME}'"
	done

	STOPPED_HOSTS=()
fi

trap - EXIT

echo "[INFO] Deployment completed successfully."
