package main

import (
	"html/template"
	"testing"
)

func BenchmarkLoadTemplates(b *testing.B) {
	for i := 0; i < b.N; i++ {
		templates = make(map[string]*template.Template, 5)
		loadTemplates()
	}
}
