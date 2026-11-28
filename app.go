package main

import "html/template"

type App struct {
	tmpl    *template.Template
	baseURL string
}
