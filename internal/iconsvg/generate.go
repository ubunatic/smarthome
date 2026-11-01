package iconsvg

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// Source files, relative to the repository root.
const (
	launcherSVG = "art/icon/ic_launcher.svg"
	badgeSVG    = "art/icon/dev_badge.svg"
)

// Generated resources, relative to the repository root.
const (
	mainBackgroundXML  = "app/src/main/res/drawable/ic_launcher_background.xml"
	mainForegroundXML  = "app/src/main/res/drawable/ic_launcher_foreground.xml"
	debugForegroundXML = "app/src/debug/res/drawable/ic_launcher_debug_foreground.xml"
)

// Generate converts the icon sources below root into every VectorDrawable icon
// resource. The debug foreground is the release foreground with the DEV badge
// composed on top, so the two cannot drift apart. The result maps slash-separated
// paths relative to root to file contents.
func Generate(root string) (map[string][]byte, error) {
	launcher, err := loadLayers(root, launcherSVG)
	if err != nil {
		return nil, err
	}
	badge, err := loadLayers(root, badgeSVG)
	if err != nil {
		return nil, err
	}
	background, err := layer(launcher, launcherSVG, "background")
	if err != nil {
		return nil, err
	}
	foreground, err := layer(launcher, launcherSVG, "foreground")
	if err != nil {
		return nil, err
	}
	devBadge, err := layer(badge, badgeSVG, "badge")
	if err != nil {
		return nil, err
	}
	debugForeground := slices.Concat(foreground, devBadge)
	return map[string][]byte{
		mainBackgroundXML: VectorDrawable(background, launcherSVG+" (background layer)"),
		mainForegroundXML: VectorDrawable(foreground, launcherSVG+" (foreground layer)"),
		debugForegroundXML: VectorDrawable(debugForeground,
			launcherSVG+" (foreground layer) with "+badgeSVG+" (badge layer)"),
	}, nil
}

func loadLayers(root, rel string) (Layers, error) {
	src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	return ParseLayers(src, rel)
}

func layer(l Layers, file, id string) ([]Item, error) {
	items, ok := l[id]
	if !ok {
		return nil, fmt.Errorf("%s: missing layer group id %q", file, id)
	}
	return items, nil
}

// Write stores each generated file below root, skipping files whose content is
// already current, and returns the paths it changed in sorted order.
func Write(root string, files map[string][]byte) ([]string, error) {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	var changed []string
	for _, name := range names {
		path := filepath.Join(root, filepath.FromSlash(name))
		old, err := os.ReadFile(path)
		if err == nil && bytes.Equal(old, files[name]) {
			continue
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return changed, err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return changed, err
		}
		if err := os.WriteFile(path, files[name], 0o644); err != nil {
			return changed, err
		}
		changed = append(changed, name)
	}
	return changed, nil
}
