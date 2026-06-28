package main

import (
	"testing"
)

func Test_greet(t *testing.T) {
	tests := []struct {
		name    string
		lang    string
		want    string
		wantErr bool
	}{
		{
			name: "English",
			lang: "en",
			want: "Hello, Universe!",
		},
		{
			name: "Italian",
			lang: "it",
			want: "Ciao, Universo!",
		},
		{
			name: "Swedish",
			lang: "sw",
			want: "Hej, Universum!",
		},
		{
			name:    "Unknown language",
			lang:    "xx",
			want:    "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := greet(tt.lang)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("greet(%q) expected error, got nil", tt.lang)
				}
				return
			}
			if err != nil {
				t.Fatalf("greet(%q) unexpected error: %v", tt.lang, err)
			}
			if got != tt.want {
				t.Errorf("greet() = %v, want %v", got, tt.want)
			}
		})
	}
}
