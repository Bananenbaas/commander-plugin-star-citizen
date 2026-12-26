package e2e

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	profileFile  = "profiles/star-citizen.toml"
	padFile      = "devices/displaypad/profiles/star-citizen.toml"
	keyboardFile = "devices/kb7/profiles/star-citizen.toml"
)

func builtTemplates(t *testing.T) string {
	t.Helper()
	build := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(repoRoot, "build.ps1"))
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build.ps1: %v: %s", err, out)
	}
	return filepath.Join(repoRoot, "dist", pluginID, "templates")
}

func madeUpFolder(t *testing.T) string {
	t.Helper()
	folder := t.TempDir()
	write(t, "", folder, markerFile)
	return folder
}

func copyInto(t *testing.T, source, folder string) {
	t.Helper()
	if err := os.CopyFS(folder, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
}

func remove(t *testing.T, folder, path string) {
	t.Helper()
	if err := os.RemoveAll(filepath.Join(folder, filepath.FromSlash(path))); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path ...string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func (c *commander) loads(t *testing.T, folder string) {
	t.Helper()
	if got := c.tell("loadlayout", folder).Error; got != "" {
		t.Errorf("Commander refuses the folder: %s", got)
	}
}

func (c *commander) refuses(t *testing.T, folder string, saying ...string) {
	t.Helper()
	got := c.tell("loadlayout", folder).Error
	for _, want := range saying {
		if !strings.Contains(got, want) {
			t.Errorf("Commander says %q, want it to name %q", got, want)
		}
	}
}

const (
	ownProfile = "name = \"My ship\"\nprogram = \"StarCitizen.exe\"\n\n[devices]\nkb7 = 1\n"
	ownDesktop = "name = \"Desktop\"\n\n[devices]\nkb7 = 0\n"
	ownLights  = `[light]

[[light.layer]]
effect = "static"
color = "#202020"

[[light.layer]]
effect = "state"
name = "quantum"
toggle = "b"
color = "#ff00ff"
keys = ["B"]

[[button]]
page = 1
position = 0
title = "QT"
state = "quantum"
`
)

func oldLightRemoved(lights string) string {
	from := strings.Index(lights, "[[light.layer]]\neffect = \"state\"")
	to := strings.Index(lights, "[[button]]")
	return lights[:from] + lights[to:]
}

func TestRealCommanderLoadsTemplates(t *testing.T) {
	program := hostProgram(t)
	templates := builtTemplates(t)
	wantsBuiltFiles(t, templates)
	ready := filepath.Join(templates, "ready")
	c := startCommander(t, program, newConfiguration(t, secret), "")

	t.Run("ready in an empty configuration", func(t *testing.T) {
		folder := madeUpFolder(t)
		copyInto(t, ready, folder)
		c.loads(t, folder)
	})
	t.Run("ready beside an own Desktop", func(t *testing.T) {
		folder := madeUpFolder(t)
		write(t, ownDesktop, folder, "profiles", "desktop.toml")
		copyInto(t, ready, folder)
		c.loads(t, folder)
	})
	t.Run("ready on a KB7 without a free profile", func(t *testing.T) {
		folder := madeUpFolder(t)
		write(t, ownDesktop, folder, "profiles", "desktop.toml")
		for slot := 1; slot < 5; slot++ {
			own := fmt.Sprintf("name = \"Game %d\"\nprogram = \"game%d.exe\"\n\n[devices]\nkb7 = %d\n", slot, slot, slot)
			write(t, own, folder, "profiles", fmt.Sprintf("game%d.toml", slot))
		}
		copyInto(t, ready, folder)
		c.loads(t, folder)
	})
	for _, without := range []string{"devices/kb7", "devices/displaypad"} {
		t.Run("ready without "+without, func(t *testing.T) {
			folder := madeUpFolder(t)
			copyInto(t, ready, folder)
			remove(t, folder, without)
			c.loads(t, folder)
		})
	}
	t.Run("parts added to a profile that is there", func(t *testing.T) {
		folder := madeUpFolder(t)
		copyInto(t, filepath.Join(ready, "media"), filepath.Join(folder, "media"))
		write(t, ownProfile, folder, "profiles", "myship.toml")
		pad := read(t, templates, "parts", "displaypad-buttons.toml")
		write(t, pad, folder, "devices", "displaypad", "profiles", "myship.toml")
		part := read(t, templates, "parts", "kb7-status-lights.toml")
		write(t, oldLightRemoved(ownLights)+"\n"+part, folder, "devices", "kb7", "profiles", "myship.toml")
		c.refuses(t, folder, "myship.toml", "quantum")
		changed := strings.Replace(oldLightRemoved(ownLights), `state = "quantum"`, `action = ["plugin star-citizen quantum_drive"]`, 1)
		write(t, changed+"\n"+part, folder, "devices", "kb7", "profiles", "myship.toml")
		c.loads(t, folder)
	})
	t.Run("a missing picture is named", func(t *testing.T) {
		folder := madeUpFolder(t)
		copyInto(t, ready, folder)
		remove(t, folder, "media/pictures/star-citizen/gear.png")
		c.refuses(t, folder, padFile, "gear.png")
	})
}

func wantsBuiltFiles(t *testing.T, templates string) {
	t.Helper()
	drawn, err := filepath.Glob(filepath.Join(repoRoot, "assets", "symbols", "*.png"))
	if err != nil || len(drawn) == 0 {
		t.Fatalf("no symbols: %v", err)
	}
	for _, file := range drawn {
		if _, err := os.Stat(filepath.Join(templates, "..", "symbols", filepath.Base(file))); err != nil {
			t.Error(err)
		}
	}
	for _, name := range []string{profileFile, padFile, keyboardFile, "media/pictures/star-citizen/gear.png", "media/symbols/star-citizen/shields.png"} {
		if _, err := fs.Stat(os.DirFS(filepath.Join(templates, "ready")), name); err != nil {
			t.Error(err)
		}
	}
	for _, folder := range []string{"pictures", "symbols"} {
		entries, err := os.ReadDir(filepath.Join(templates, "..", folder))
		if err != nil || len(entries) == 0 {
			t.Errorf("the built folder has no %s: %v", folder, err)
		}
	}
}
