package photocompose

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testWebP(width, height int) []byte {
	data := make([]byte, 26)
	copy(data[:4], "RIFF")
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
	copy(data[8:16], "WEBPVP8L")
	binary.LittleEndian.PutUint32(data[16:20], 5)
	data[20] = 0x2f
	binary.LittleEndian.PutUint32(data[21:25], uint32(width-1)|uint32(height-1)<<14)
	return data
}

func TestWebPSizeRejectsTruncationAndMissingImage(t *testing.T) {
	valid := testWebP(1200, 1600)
	width, height, err := WebPSize(valid)
	if err != nil || width != 1200 || height != 1600 {
		t.Fatalf("dimensions=%dx%d err=%v", width, height, err)
	}
	for _, change := range []func([]byte) []byte{
		func(v []byte) []byte { return v[:len(v)-1] },
		func(v []byte) []byte { copy(v[8:12], "xxxx"); return v },
		func(v []byte) []byte { copy(v[12:16], "EXIF"); return v },
		func(v []byte) []byte { v[20] = 0; return v },
		func(v []byte) []byte { v[24] |= 0xe0; return v },
		func(v []byte) []byte { binary.LittleEndian.PutUint32(v[16:20], 100); return v },
	} {
		if _, _, err := WebPSize(change(bytes.Clone(valid))); err == nil {
			t.Fatal("accepted corrupt WebP container")
		}
	}
}

func rendererFixture(t *testing.T) (*Renderer, Request, string) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is required for bridge tests")
	}
	dir := t.TempDir()
	scripts := filepath.Join(dir, "scripts with spaces")
	if err := os.Mkdir(scripts, 0o700); err != nil {
		t.Fatal(err)
	}
	program := `import argparse,json,os,subprocess,sys,time
p=argparse.ArgumentParser()
for name in ('mode','source','template','output','texts','layout','magick'): p.add_argument('--'+name)
a=p.parse_args()
mode=os.environ.get('PHOTO_COMPOSE_TEST_MODE','ok')
if mode=='sleep':
 subprocess.Popen([sys.executable,'-c','import time; time.sleep(30)'])
 time.sleep(30)
if mode=='failure':
 print('bad template '+('x'*100000),file=sys.stderr)
 sys.exit(2)
if a.texts:
 with open(a.texts) as f: texts=json.load(f)
else: texts=[]
with open(os.path.join(os.path.dirname(__file__),'args.json'),'w') as f: json.dump({'mode':a.mode,'source':a.source,'template':a.template,'texts':texts,'layout':a.layout,'magick':a.magick},f)
with open(a.template,'rb') as f: data=f.read()
with open(a.output,'wb') as f: f.write(b'not a WebP' if mode=='invalid' else data)
`
	if err := os.WriteFile(filepath.Join(scripts, "render.py"), []byte(program), 0o600); err != nil {
		t.Fatal(err)
	}
	template := filepath.Join(dir, "template ; literal.webp")
	source := filepath.Join(dir, "source $(literal).png")
	if err := os.WriteFile(template, testWebP(1200, 1600), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("input"), 0o600); err != nil {
		t.Fatal(err)
	}
	renderer, err := New(Config{PythonPath: python, ScriptsDir: scripts, MagickPath: "convert ; literal", TempDir: dir, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return renderer, Request{Mode: "main", SourcePath: source, TemplatePath: template, Texts: []string{"лобовое стекло", "@car $(literal)", "2000-2026", "название", "option%literal"}, LayoutPath: "layout ; literal.json"}, dir
}

func noRenderTemps(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "steklo-compose-") {
			t.Fatalf("composition directory survived: %s", entry.Name())
		}
	}
}

func TestRendererPassesArgumentsWithoutShellAndCleansFiles(t *testing.T) {
	renderer, request, dir := rendererFixture(t)
	result, err := renderer.Render(context.Background(), request)
	if err != nil || result.Width != 1200 || result.Height != 1600 || !bytes.Equal(result.Data, testWebP(1200, 1600)) {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	data, err := os.ReadFile(filepath.Join(renderer.config.ScriptsDir, "args.json"))
	if err != nil {
		t.Fatal(err)
	}
	var args struct {
		Mode, Source, Template, Layout, Magick string
		Texts                                  []string
	}
	if err := json.Unmarshal(data, &args); err != nil {
		t.Fatal(err)
	}
	if args.Source != request.SourcePath || args.Template != request.TemplatePath || args.Layout != request.LayoutPath || args.Magick != renderer.config.MagickPath || args.Texts[1] != request.Texts[1] {
		t.Fatalf("literal arguments were changed: %+v", args)
	}
	noRenderTemps(t, dir)
}

func TestCatalogAndOptionsRenderWithoutLogoTemplate(t *testing.T) {
	for _, mode := range []string{"catalog", "options"} {
		t.Run(mode, func(t *testing.T) {
			renderer, request, dir := rendererFixture(t)
			fixture := filepath.Join(dir, "result.webp")
			if err := os.WriteFile(fixture, testWebP(1200, 900), 0o600); err != nil {
				t.Fatal(err)
			}
			program := `import argparse,json,pathlib
p=argparse.ArgumentParser()
for name in ('mode','source','template','output','texts','layout','magick'): p.add_argument('--'+name)
a=p.parse_args()
assert a.template is None, 'logo-free composition must not require a template'
with open(a.texts, encoding='utf-8') as f: values=json.load(f)
if a.mode=='catalog': assert values==['Toyota Camry XV70','2017-24','(Тойота Камри)']
else: assert values==['ОКНА В ШЁЛКЕ ПОД ОПЦИИ','@камера %[literal]']
pathlib.Path(a.output).write_bytes(pathlib.Path(__file__).parents[1].joinpath('result.webp').read_bytes())
`
			if err := os.WriteFile(filepath.Join(renderer.config.ScriptsDir, "render.py"), []byte(program), 0o600); err != nil {
				t.Fatal(err)
			}
			request.Mode, request.TemplatePath = mode, ""
			request.Texts = []string{"Toyota Camry XV70", "2017-24", "(Тойота Камри)"}
			request.Labels = []string{"ОКНА В ШЁЛКЕ ПОД ОПЦИИ", "@камера %[literal]"}
			result, err := renderer.Render(context.Background(), request)
			if err != nil {
				t.Fatal(err)
			}
			if result.Width != 1200 || result.Height != 900 {
				t.Fatalf("unexpected caption composition dimensions: %+v", result)
			}
			noRenderTemps(t, dir)
		})
	}
}

func TestRendererFailuresLeaveNoOutput(t *testing.T) {
	for _, mode := range []string{"failure", "invalid", "wrong_dimensions"} {
		t.Run(mode, func(t *testing.T) {
			renderer, request, dir := rendererFixture(t)
			t.Setenv("PHOTO_COMPOSE_TEST_MODE", mode)
			if mode == "wrong_dimensions" {
				if err := os.WriteFile(request.TemplatePath, testWebP(640, 480), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			_, err := renderer.Render(context.Background(), request)
			if err == nil {
				t.Fatal("expected renderer failure")
			}
			if len(err.Error()) > 4300 {
				t.Fatal("script logs were not bounded")
			}
			noRenderTemps(t, dir)
		})
	}
}

func TestRendererCancelsProcessGroup(t *testing.T) {
	renderer, request, dir := rendererFixture(t)
	t.Setenv("PHOTO_COMPOSE_TEST_MODE", "sleep")
	renderer.config.Timeout = 50 * time.Millisecond
	started := time.Now()
	_, err := renderer.Render(context.Background(), request)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if time.Since(started) > 3*time.Second {
		t.Fatal("renderer cancellation did not stop subprocesses promptly")
	}
	noRenderTemps(t, dir)
}

func TestScriptErrorCodeSurvivesLiteralDiagnostics(t *testing.T) {
	failure := errors.New("process failed")
	result := scriptRenderError(failure, "STEKLO_RENDER_ERROR {\"code\":\"TEMPLATE_OPAQUE\",\"message\":\"template /private/path cannot expose photo\"}\n")
	if result.Code != "TEMPLATE_OPAQUE" || result.Message != "template /private/path cannot expose photo" || !errors.Is(result, failure) {
		t.Fatalf("unexpected script error: %+v", result)
	}
	result = scriptRenderError(failure, "STEKLO_RENDER_ERROR broken JSON")
	if result.Code != "RENDER_FAILED" {
		t.Fatalf("malformed diagnostic returned code %s", result.Code)
	}
	result = scriptRenderError(&exec.Error{Name: "missing-python", Err: exec.ErrNotFound}, "")
	if result.Code != "RENDER_UNAVAILABLE" {
		t.Fatalf("missing executable returned code %s", result.Code)
	}
}

func TestEquipmentRendererBridgePreservesSelectedInputs(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is required")
	}
	work := t.TempDir()
	var paths []string
	for index := range 3 {
		path := filepath.Join(work, fmt.Sprintf("equipment-%d.png", index))
		if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	fixture := filepath.Join(work, "result.webp")
	os.WriteFile(fixture, testWebP(1200, 1200), 0o600)
	program := `import argparse,json,pathlib
p=argparse.ArgumentParser()
p.add_argument('--mode');p.add_argument('--source',action='append');p.add_argument('--output');p.add_argument('--texts');p.add_argument('--template')
a=p.parse_args()
assert a.mode=='equipment' and len(a.source)==3 and a.template is None
with open(a.texts) as f: assert json.load(f)==['АНТЕННА']
pathlib.Path(a.output).write_bytes(pathlib.Path(__file__).with_name('result.webp').read_bytes())
`
	os.WriteFile(filepath.Join(work, "render.py"), []byte(program), 0o600)
	renderer, _ := New(Config{PythonPath: python, ScriptsDir: work})
	result, err := renderer.Render(context.Background(), Request{Mode: "equipment", SourcePaths: paths, Labels: []string{"АНТЕННА"}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Width != 1200 || result.Height != 1200 {
		t.Fatalf("unexpected dimensions: %+v", result)
	}
	if _, err := renderer.Render(context.Background(), Request{Mode: "equipment", SourcePaths: append(paths, paths...)}); err == nil {
		t.Fatal("accepted more than four equipment photos")
	}
}
