package models

import (
	"reflect"
	"testing"
)

func TestGlassPropertyListScan(t *testing.T) {
	tests := []struct {
		name    string
		source  any
		want    GlassPropertyList
		wantErr bool
	}{
		{
			name:   "string",
			source: "{athermal,solar_control,acoustic}",
			want: GlassPropertyList{
				GlassPropertyAthermal,
				GlassPropertySolarControl,
				GlassPropertyAcoustic,
			},
		},
		{
			name:   "bytes",
			source: []byte("{hud,hydrophobic}"),
			want: GlassPropertyList{
				GlassPropertyHUD,
				GlassPropertyHydrophobic,
			},
		},
		{
			name:   "empty",
			source: "{}",
			want:   GlassPropertyList{},
		},
		{
			name:   "null",
			source: nil,
			want:   nil,
		},
		{
			name:    "invalid property",
			source:  "{athermal,invalid}",
			wantErr: true,
		},
		{
			name:    "invalid array",
			source:  "athermal",
			wantErr: true,
		},
		{
			name:    "unsupported source",
			source:  1,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got GlassPropertyList
			err := got.Scan(tt.source)
			if tt.wantErr {
				if err == nil {
					t.Fatal("Scan() error = nil, want error")
				}
				return
			}

			if err != nil {
				t.Fatalf("Scan() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Scan() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestGlassPropertyListValue(t *testing.T) {
	tests := []struct {
		name    string
		value   GlassPropertyList
		want    string
		wantErr bool
	}{
		{
			name:  "values",
			value: GlassPropertyList{GlassPropertyAthermal, GlassPropertySolarControl, GlassPropertyHUD},
			want:  "{athermal,solar_control,hud}",
		},
		{
			name:  "empty",
			value: GlassPropertyList{},
			want:  "{}",
		},
		{
			name:    "invalid",
			value:   GlassPropertyList{GlassProperty("invalid")},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.value.Value()
			if tt.wantErr {
				if err == nil {
					t.Fatal("Value() error = nil, want error")
				}
				return
			}

			if err != nil {
				t.Fatalf("Value() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("Value() = %#v, want %q", got, tt.want)
			}
		})
	}
}
