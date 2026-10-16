// Package cardgen generates marketplace product-card titles and descriptions
// from versioned templates, reusable text blocks, and product/vehicle offer
// data.
//
// The rendering process is:
//
//  1. NewEngine creates an engine and registers the built-in Go renderers.
//  2. Render validates that the template is active and applicable to the
//     product kind, then orders its blocks.
//  3. Each active block orders and filters its lines by condition, priority,
//     and selection group.
//  4. Each selected line either uses its static text_template, calls a
//     registered renderer_code, or combines both through the {{ value }}
//     placeholder.
//  5. Render joins the resulting lines into blocks and routes every block to
//     the title or description output field.
package cardgen

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Renderer builds the dynamic text for one snapshot line from product and
// vehicle offer data.
type Renderer func(Input, SnapshotLine) (string, error)

// Engine resolves renderer codes and renders a complete template snapshot.
type Engine struct {
	renderers map[string]Renderer
}

// renderedLine keeps the source line together with its rendered text while a
// block is being assembled.
type renderedLine struct {
	line SnapshotLine
	text string
}

// NewEngine returns an engine with all built-in renderers registered.
func NewEngine() *Engine {
	engine := &Engine{renderers: make(map[string]Renderer)}
	registerDefaultRenderers(engine)
	return engine
}

// Register associates a renderer code from card_block_lines with its Go
// implementation. Register can also replace a built-in renderer.
func (engine *Engine) Register(code string, renderer Renderer) {
	engine.renderers[code] = renderer
}

// Render validates and renders a template snapshot into marketplace title and
// description fields.
func (engine *Engine) Render(snapshot TemplateSnapshot, input Input) (Output, error) {
	blocks, err := engine.RenderBlocks(snapshot, input)
	if err != nil {
		return Output{}, err
	}

	var title strings.Builder
	var description strings.Builder
	for _, block := range blocks {
		destination := &description
		if block.OutputField == "title" {
			destination = &title
		}
		if destination.Len() > 0 {
			destination.WriteString(block.SeparatorBefore)
		}
		destination.WriteString(block.Text)
	}

	return Output{
		Title:       strings.TrimSpace(title.String()),
		Description: strings.TrimSpace(description.String()),
	}, nil
}

// RenderBlocks validates a template snapshot and renders its nonempty active
// blocks in deterministic template order. It applies the same conditions,
// selection groups, priorities, and renderers as Render, preserving each
// block's metadata instead of flattening its text into marketplace fields.
func (engine *Engine) RenderBlocks(snapshot TemplateSnapshot, input Input) ([]RenderedBlock, error) {
	if !snapshot.Template.IsActive {
		return nil, fmt.Errorf("card template %q is inactive", snapshot.Template.Code)
	}
	if snapshot.Template.ProductKindID != nil && *snapshot.Template.ProductKindID != input.ProductKindID {
		return nil, fmt.Errorf(
			"card template %q does not apply to product kind %d",
			snapshot.Template.Code,
			input.ProductKindID,
		)
	}

	blocks := append([]SnapshotBlock(nil), snapshot.Blocks...)
	sort.SliceStable(blocks, func(left int, right int) bool {
		if blocks[left].SortOrder != blocks[right].SortOrder {
			return blocks[left].SortOrder < blocks[right].SortOrder
		}
		return blocks[left].ID < blocks[right].ID
	})

	rendered := make([]RenderedBlock, 0, len(blocks))
	for _, block := range blocks {
		if !block.IsActive {
			continue
		}

		blockText, err := engine.renderBlock(block, input)
		if err != nil {
			return nil, fmt.Errorf("render block %q: %w", block.Code, err)
		}
		if blockText == "" {
			continue
		}

		switch block.OutputField {
		case "title", "description":
		default:
			return nil, fmt.Errorf("unsupported output field %q", block.OutputField)
		}
		rendered = append(rendered, RenderedBlock{
			ID:              block.ID,
			Code:            block.Code,
			OutputField:     block.OutputField,
			SortOrder:       block.SortOrder,
			SeparatorBefore: block.SeparatorBefore,
			Text:            blockText,
		})
	}

	return rendered, nil
}

// renderBlock renders the active matching lines of one block in deterministic
// order and joins them with line breaks.
func (engine *Engine) renderBlock(block SnapshotBlock, input Input) (string, error) {
	lines := append([]SnapshotLine(nil), block.Lines...)
	sort.SliceStable(lines, func(left int, right int) bool {
		if lines[left].SortOrder != lines[right].SortOrder {
			return lines[left].SortOrder < lines[right].SortOrder
		}
		if lines[left].Priority != lines[right].Priority {
			return lines[left].Priority < lines[right].Priority
		}
		return lines[left].ID < lines[right].ID
	})

	selectedGroups := make(map[string]struct{})
	rendered := make([]renderedLine, 0, len(lines))
	for _, line := range lines {
		if !line.IsActive || !conditionMatches(line.Condition, input) {
			continue
		}
		if line.SelectionGroup != nil {
			group := strings.TrimSpace(*line.SelectionGroup)
			if _, selected := selectedGroups[group]; selected {
				continue
			}
		}

		text, err := engine.renderLine(line, input)
		if err != nil {
			return "", fmt.Errorf("render line %q: %w", line.Code, err)
		}
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		if line.SelectionGroup != nil {
			selectedGroups[strings.TrimSpace(*line.SelectionGroup)] = struct{}{}
		}
		if separator := stringParam(line.Params, "separator_before"); separator != "" {
			separatorCondition, hasSeparatorCondition := conditionParam(
				line.Params,
				"separator_before_condition",
			)
			if !hasSeparatorCondition || conditionMatches(separatorCondition, input) {
				text = separator + text
			}
		}
		rendered = append(rendered, renderedLine{line: line, text: text})
	}

	parts := make([]string, 0, len(rendered))
	for _, item := range rendered {
		parts = append(parts, item.text)
	}

	return strings.Join(parts, "\n"), nil
}

// renderLine resolves the optional Go renderer and combines its result with
// the line's static text template.
func (engine *Engine) renderLine(line SnapshotLine, input Input) (string, error) {
	value := ""
	if line.RendererCode != nil {
		code := strings.TrimSpace(*line.RendererCode)
		renderer, ok := engine.renderers[code]
		if !ok {
			return "", fmt.Errorf("renderer %q is not registered", code)
		}
		var err error
		value, err = renderer(input, line)
		if err != nil {
			return "", err
		}
	}

	template := line.TextTemplate
	if strings.Contains(template, "{{ value }}") {
		return strings.ReplaceAll(template, "{{ value }}", value), nil
	}
	if strings.TrimSpace(template) != "" && line.RendererCode == nil {
		return template, nil
	}
	if strings.TrimSpace(template) != "" && value != "" {
		return template + value, nil
	}

	return value, nil
}

// conditionMatches evaluates an empty, all, any, or single line condition
// against the rendering input.
func conditionMatches(condition map[string]any, input Input) bool {
	if len(condition) == 0 {
		return true
	}
	if all, ok := condition["all"].([]any); ok {
		for _, raw := range all {
			item, ok := raw.(map[string]any)
			if !ok || !atomicConditionMatches(item, input) {
				return false
			}
		}
		return true
	}
	if alternatives, ok := condition["any"].([]any); ok {
		for _, raw := range alternatives {
			item, ok := raw.(map[string]any)
			if ok && atomicConditionMatches(item, input) {
				return true
			}
		}
		return false
	}

	return atomicConditionMatches(condition, input)
}

// atomicConditionMatches evaluates one field/operator/value condition.
func atomicConditionMatches(condition map[string]any, input Input) bool {
	field, _ := condition["field"].(string)
	operator, _ := condition["op"].(string)
	wanted := condition["value"]
	actual, exists := conditionFieldValue(field, input)
	if !exists {
		return false
	}

	switch operator {
	case "eq":
		return valuesEqual(actual, wanted)
	case "in":
		values, ok := wanted.([]any)
		if !ok {
			return false
		}
		for _, value := range values {
			if valuesEqual(actual, value) {
				return true
			}
		}
		return false
	case "contains":
		wantedText, ok := wanted.(string)
		if !ok {
			return false
		}
		switch current := actual.(type) {
		case map[string]bool:
			return current[wantedText]
		case []string:
			for _, value := range current {
				if value == wantedText {
					return true
				}
			}
		case string:
			return strings.Contains(current, wantedText)
		}
	}

	return false
}

// conditionFieldValue maps a condition field name stored in JSON to its value
// in Input.
func conditionFieldValue(field string, input Input) (any, bool) {
	switch field {
	case "product.glass_property":
		return input.Properties, true
	case "product.features":
		return input.Features, true
	case "product.brand.brand_group_id":
		return input.Brand.BrandGroupID, true
	case "product.brand.code":
		return input.Brand.Code, true
	case "product.is_active":
		return input.IsActive, true
	case "product.product_kind_id":
		return input.ProductKindID, true
	case "product.vehicle_steering_position_code":
		return input.SteeringPositionCode, true
	default:
		return nil, false
	}
}

// valuesEqual compares condition values using JSON representation first and a
// formatted textual representation as a fallback.
func valuesEqual(left any, right any) bool {
	leftJSON, leftErr := json.Marshal(left)
	rightJSON, rightErr := json.Marshal(right)
	if leftErr == nil && rightErr == nil && string(leftJSON) == string(rightJSON) {
		return true
	}

	return fmt.Sprint(left) == fmt.Sprint(right)
}

// stringParam returns a string parameter from a snapshot line parameter map.
func stringParam(params map[string]any, key string) string {
	value, _ := params[key].(string)
	return value
}

// conditionParam reads an optional nested line condition from renderer params.
func conditionParam(params map[string]any, key string) (map[string]any, bool) {
	value, ok := params[key].(map[string]any)
	return value, ok
}
