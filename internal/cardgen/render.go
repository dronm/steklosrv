package cardgen

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type Renderer func(Input, SnapshotLine) (string, error)

type Engine struct {
	renderers map[string]Renderer
}

type renderedLine struct {
	line SnapshotLine
	text string
}

func NewEngine() *Engine {
	engine := &Engine{renderers: make(map[string]Renderer)}
	registerDefaultRenderers(engine)
	return engine
}

func (engine *Engine) Register(code string, renderer Renderer) {
	engine.renderers[code] = renderer
}

func (engine *Engine) Render(snapshot TemplateSnapshot, input Input) (Output, error) {
	if !snapshot.Template.IsActive {
		return Output{}, fmt.Errorf("card template %q is inactive", snapshot.Template.Code)
	}
	if snapshot.Template.ProductKindID != nil && *snapshot.Template.ProductKindID != input.ProductKindID {
		return Output{}, fmt.Errorf(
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

	var title strings.Builder
	var description strings.Builder
	for _, block := range blocks {
		if !block.IsActive {
			continue
		}

		blockText, err := engine.renderBlock(block, input)
		if err != nil {
			return Output{}, fmt.Errorf("render block %q: %w", block.Code, err)
		}
		if blockText == "" {
			continue
		}

		var destination *strings.Builder
		switch block.OutputField {
		case "title":
			destination = &title
		case "description":
			destination = &description
		default:
			return Output{}, fmt.Errorf("unsupported output field %q", block.OutputField)
		}
		if destination.Len() > 0 {
			destination.WriteString(block.SeparatorBefore)
		}
		destination.WriteString(blockText)
	}

	return Output{
		Title:       strings.TrimSpace(title.String()),
		Description: strings.TrimSpace(description.String()),
	}, nil
}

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
			text = separator + text
		}
		rendered = append(rendered, renderedLine{line: line, text: text})
	}

	parts := make([]string, 0, len(rendered))
	for _, item := range rendered {
		parts = append(parts, item.text)
	}

	return strings.Join(parts, "\n"), nil
}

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
	default:
		return nil, false
	}
}

func valuesEqual(left any, right any) bool {
	leftJSON, leftErr := json.Marshal(left)
	rightJSON, rightErr := json.Marshal(right)
	if leftErr == nil && rightErr == nil && string(leftJSON) == string(rightJSON) {
		return true
	}

	return fmt.Sprint(left) == fmt.Sprint(right)
}

func stringParam(params map[string]any, key string) string {
	value, _ := params[key].(string)
	return value
}
