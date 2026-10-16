package cardgen

import (
	"reflect"
	"strings"
	"testing"
)

func TestRenderBlocksPreservesOrderedIdentityAndMarketplaceOutput(t *testing.T) {
	t.Parallel()

	snapshot := TemplateSnapshot{
		Template: SnapshotTemplate{Code: "site", IsActive: true},
		Blocks: []SnapshotBlock{
			{
				ID: 40, Code: "later_title", OutputField: "title", SortOrder: 30,
				SeparatorBefore: " / ", IsActive: true,
				Lines: []SnapshotLine{{ID: 4, TextTemplate: "second title", IsActive: true}},
			},
			{
				ID: 30, Code: "later_description", OutputField: "description", SortOrder: 20,
				SeparatorBefore: "\n\n", IsActive: true,
				Lines: []SnapshotLine{{ID: 3, TextTemplate: "second description", IsActive: true}},
			},
			{
				ID: 20, Code: "first_description", OutputField: "description", SortOrder: 10,
				SeparatorBefore: "ignored before first description", IsActive: true,
				Lines: []SnapshotLine{
					{ID: 2, SortOrder: 20, TextTemplate: " second line ", IsActive: true},
					{ID: 1, SortOrder: 10, TextTemplate: " first line ", IsActive: true},
				},
			},
			{
				ID: 10, Code: "first_title", OutputField: "title", SortOrder: 10,
				SeparatorBefore: "ignored before first title", IsActive: true,
				Lines: []SnapshotLine{{ID: 1, TextTemplate: " first title ", IsActive: true}},
			},
		},
	}
	before := append([]SnapshotBlock(nil), snapshot.Blocks...)
	beforeLines := append([]SnapshotLine(nil), snapshot.Blocks[2].Lines...)
	engine := NewEngine()

	blocks, err := engine.RenderBlocks(snapshot, Input{})
	if err != nil {
		t.Fatalf("RenderBlocks(): %v", err)
	}
	want := []RenderedBlock{
		{ID: 10, Code: "first_title", OutputField: "title", SortOrder: 10, SeparatorBefore: "ignored before first title", Text: "first title"},
		{ID: 20, Code: "first_description", OutputField: "description", SortOrder: 10, SeparatorBefore: "ignored before first description", Text: "first line\nsecond line"},
		{ID: 30, Code: "later_description", OutputField: "description", SortOrder: 20, SeparatorBefore: "\n\n", Text: "second description"},
		{ID: 40, Code: "later_title", OutputField: "title", SortOrder: 30, SeparatorBefore: " / ", Text: "second title"},
	}
	if !reflect.DeepEqual(blocks, want) {
		t.Fatalf("RenderBlocks() = %#v, want %#v", blocks, want)
	}
	if !reflect.DeepEqual(snapshot.Blocks, before) || !reflect.DeepEqual(snapshot.Blocks[2].Lines, beforeLines) {
		t.Fatal("RenderBlocks changed the source snapshot order")
	}

	output, err := engine.Render(snapshot, Input{})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	if output.Title != "first title / second title" || output.Description != "first line\nsecond line\n\nsecond description" {
		t.Fatalf("marketplace output changed: %#v", output)
	}
}

func TestRenderBlocksOmitsInactiveAndUnmatchedText(t *testing.T) {
	t.Parallel()

	group := "options"
	emptyRenderer := "empty"
	engine := NewEngine()
	engine.Register(emptyRenderer, func(Input, SnapshotLine) (string, error) {
		return "  ", nil
	})
	snapshot := TemplateSnapshot{
		Template: SnapshotTemplate{Code: "site", IsActive: true},
		Blocks: []SnapshotBlock{
			{
				ID: 1, Code: "inactive", OutputField: "unsupported", IsActive: false,
				Lines: []SnapshotLine{{TextTemplate: "hidden", IsActive: true}},
			},
			{
				ID: 2, Code: "empty", OutputField: "unsupported", IsActive: true,
				Lines: []SnapshotLine{
					{ID: 1, TextTemplate: "disabled", IsActive: false},
					{ID: 2, TextTemplate: "acoustic", Condition: propertyCondition("acoustic"), IsActive: true},
					{ID: 3, TextTemplate: " \t ", IsActive: true},
				},
			},
			{
				ID: 3, Code: "available", OutputField: "description", IsActive: true,
				Lines: []SnapshotLine{
					{ID: 1, Priority: 10, RendererCode: &emptyRenderer, SelectionGroup: &group, IsActive: true},
					{ID: 2, Priority: 20, TextTemplate: "fallback", SelectionGroup: &group, IsActive: true},
					{ID: 3, Priority: 30, TextTemplate: "already selected", SelectionGroup: &group, IsActive: true},
				},
			},
		},
	}
	blocks, err := engine.RenderBlocks(snapshot, Input{})
	if err != nil {
		t.Fatalf("RenderBlocks(): %v", err)
	}
	if len(blocks) != 1 || blocks[0].Code != "available" || blocks[0].Text != "fallback" {
		t.Fatalf("inactive, empty, or selected-group text leaked into output: %#v", blocks)
	}
	output, err := engine.Render(snapshot, Input{})
	if err != nil || output.Description != "fallback" {
		t.Fatalf("Render() = %#v, %v; want existing empty-block behavior", output, err)
	}
}

func TestRenderBlocksValidatesTemplateAndRenderedOutputFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		snapshot TemplateSnapshot
		input    Input
		wantErr  string
	}{
		{
			name:     "inactive template",
			snapshot: TemplateSnapshot{Template: SnapshotTemplate{Code: "inactive"}},
			wantErr:  "card template \"inactive\" is inactive",
		},
		{
			name:     "different product kind",
			snapshot: TemplateSnapshot{Template: SnapshotTemplate{Code: "kind", ProductKindID: intPointer(1), IsActive: true}},
			input:    Input{ProductKindID: 2},
			wantErr:  "does not apply to product kind 2",
		},
		{
			name: "unsupported output field",
			snapshot: TemplateSnapshot{
				Template: SnapshotTemplate{Code: "site", IsActive: true},
				Blocks:   []SnapshotBlock{{Code: "invalid", OutputField: "body", IsActive: true, Lines: []SnapshotLine{{TextTemplate: "text", IsActive: true}}}},
			},
			wantErr: "unsupported output field \"body\"",
		},
		{
			name: "unknown renderer",
			snapshot: TemplateSnapshot{
				Template: SnapshotTemplate{Code: "site", IsActive: true},
				Blocks:   []SnapshotBlock{{Code: "bad_renderer", OutputField: "description", IsActive: true, Lines: []SnapshotLine{activeRendererLine(1, "bad_line", "missing", 0)}}},
			},
			wantErr: "render block \"bad_renderer\": render line \"bad_line\": renderer \"missing\" is not registered",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			blocks, err := engine.RenderBlocks(test.snapshot, test.input)
			if err == nil || !strings.Contains(err.Error(), test.wantErr) || blocks != nil {
				t.Fatalf("RenderBlocks() = %#v, %v; want error containing %q", blocks, err, test.wantErr)
			}
			output, renderErr := engine.Render(test.snapshot, test.input)
			if renderErr == nil || renderErr.Error() != err.Error() || output != (Output{}) {
				t.Fatalf("Render() = %#v, %v; want identical validation", output, renderErr)
			}
		})
	}
}

func TestRenderBlocksReusesExistingWindscreenRules(t *testing.T) {
	t.Parallel()

	snapshot := TemplateSnapshot{
		Template: SnapshotTemplate{Code: "windscreen_site", ProductKindID: intPointer(1), IsActive: true},
		Blocks: []SnapshotBlock{{
			ID: 1, Code: "base_description", OutputField: "description", IsActive: true,
			Lines: []SnapshotLine{
				activeRendererLine(1, "product_intro", "product_intro", 100),
				activeRendererLine(2, "glass_properties", "glass_properties", 200),
				activeRendererLine(3, "vehicle_applicability", "vehicle_applicability", 300),
			},
		}},
	}
	input := Input{
		ProductKindID: 1, EurocodeGlassTypeCode: "A",
		Brand:    Brand{Name: "AGC Automotive", CountryName: "Япония", BrandGroupID: 1},
		Features: map[string]bool{"light_sensor": true}, Properties: map[string]bool{"acoustic": true},
		VehicleApplicability: []string{"Toyota Camry XV70 (2017-2024 г.)"},
	}
	engine := NewEngine()
	blocks, err := engine.RenderBlocks(snapshot, input)
	if err != nil {
		t.Fatalf("RenderBlocks(): %v", err)
	}
	output, err := engine.Render(snapshot, input)
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	if len(blocks) != 1 || blocks[0].Text != output.Description {
		t.Fatalf("structured output does not match marketplace fixture: %#v, %#v", blocks, output)
	}
	for _, text := range []string{"AGC Automotive", "датчик света", "Toyota Camry XV70"} {
		if !strings.Contains(blocks[0].Text, text) {
			t.Fatalf("existing renderer text %q missing from structured block %q", text, blocks[0].Text)
		}
	}
}
