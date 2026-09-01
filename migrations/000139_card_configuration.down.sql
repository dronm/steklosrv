BEGIN;

REVOKE USAGE, SELECT
	ON SEQUENCE
		public.card_templates_id_seq,
		public.card_blocks_id_seq,
		public.card_block_lines_id_seq
	FROM steklo;

REVOKE SELECT
	ON TABLE
		public.card_templates_list,
		public.card_blocks_list,
		public.card_template_blocks_list,
		public.card_block_lines_list
	FROM steklo;

REVOKE SELECT, INSERT, UPDATE, DELETE
	ON TABLE
		public.card_templates,
		public.card_blocks,
		public.card_template_blocks,
		public.card_block_lines
	FROM steklo;

DELETE FROM public.role_permissions
WHERE permission_code LIKE 'cardTemplate.%'
	OR permission_code LIKE 'cardBlock.%'
	OR permission_code LIKE 'cardTemplateBlock.%'
	OR permission_code LIKE 'cardBlockLine.%';

DELETE FROM public.permissions
WHERE code LIKE 'cardTemplate.%'
	OR code LIKE 'cardBlock.%'
	OR code LIKE 'cardTemplateBlock.%'
	OR code LIKE 'cardBlockLine.%';

DROP VIEW IF EXISTS public.card_block_lines_list;
DROP VIEW IF EXISTS public.card_template_blocks_list;
DROP VIEW IF EXISTS public.card_blocks_list;
DROP VIEW IF EXISTS public.card_templates_list;

DROP TABLE IF EXISTS public.card_block_lines;
DROP TABLE IF EXISTS public.card_template_blocks;
DROP TABLE IF EXISTS public.card_blocks;
DROP TABLE IF EXISTS public.card_templates;

DROP FUNCTION IF EXISTS public.card_configuration_bump_templates_for_line();
DROP FUNCTION IF EXISTS public.card_configuration_bump_templates_for_block();
DROP FUNCTION IF EXISTS public.card_configuration_bump_template_for_mapping();
DROP FUNCTION IF EXISTS public.card_templates_before_update();
DROP FUNCTION IF EXISTS public.card_configuration_set_updated_at();

COMMIT;
