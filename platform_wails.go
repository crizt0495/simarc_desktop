//go:build !web

package main

import (
	"context"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// fileFilter adalah bentuk netral filter dialog berkas yang dipakai kode
// aplikasi. Implementasi desktop menerjemahkannya ke Wails, implementasi web
// tidak memakai dialog OS sama sekali.
type fileFilter struct {
	DisplayName string
	Pattern     string
}

func platformQuit(ctx context.Context) {
	wailsruntime.Quit(ctx)
}

func platformSaveFileDialog(ctx context.Context, title, defaultFilename string, filters []fileFilter) (string, error) {
	return wailsruntime.SaveFileDialog(ctx, wailsruntime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: defaultFilename,
		Filters:         toWailsFilters(filters),
	})
}

func platformOpenFileDialog(ctx context.Context, title string, filters []fileFilter) (string, error) {
	return wailsruntime.OpenFileDialog(ctx, wailsruntime.OpenDialogOptions{
		Title:   title,
		Filters: toWailsFilters(filters),
	})
}

func toWailsFilters(filters []fileFilter) []wailsruntime.FileFilter {
	if len(filters) == 0 {
		return nil
	}
	out := make([]wailsruntime.FileFilter, 0, len(filters))
	for _, f := range filters {
		out = append(out, wailsruntime.FileFilter{DisplayName: f.DisplayName, Pattern: f.Pattern})
	}
	return out
}
