package zapret

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStrategiesAndChange(t *testing.T) {
	dir := t.TempDir()
	strategies := filepath.Join(dir, "strategies")
	if err := os.MkdirAll(strategies, 0755); err != nil {
		t.Fatal(err)
	}
	base := "FWTYPE=nftables\n#NFQWS2_OPT=\nIFACE_LAN=eth0\n"
	if err := os.WriteFile(filepath.Join(strategies, "config.base"), []byte(base), 0644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"general", "general (ALT)", "general (ALT2)", "general (ALT10)", "general (ALT14)"} {
		content := "# " + name + "\nNFQWS2_OPT=\"\n--name=" + name + "\n\"\n"
		if err := os.WriteFile(filepath.Join(strategies, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	engine := filepath.Join(dir, "zapret2")
	os.MkdirAll(filepath.Join(engine, "nfq2"), 0755)
	os.WriteFile(filepath.Join(engine, "nfq2", "nfqws2"), []byte("#!/bin/sh\necho 'command line parameters verified'\n"), 0755)

	t.Setenv("ZAPRET_DIR", dir)
	if strategy, err := CurrentStrategy(); err != nil || strategy != "" {
		t.Fatalf("initial strategy = %q, %v", strategy, err)
	}
	names, err := AvailableStrategies()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"general", "general (ALT)", "general (ALT2)", "general (ALT10)", "general (ALT14)"}
	if strings.Join(names, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v want %v", names, want)
	}

	if err := ChangeStrategy(4); err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(config), "# general (ALT10)\n") || !strings.Contains(string(config), "--name=general (ALT10)") {
		t.Fatalf("bad config:\n%s", config)
	}
	if !strings.Contains(string(config), "FWTYPE=nftables") || !strings.Contains(string(config), "IFACE_LAN=eth0") {
		t.Fatalf("settings lost:\n%s", config)
	}
	if strategy, err := CurrentStrategy(); err != nil || strategy != "general (ALT10)" {
		t.Fatalf("current strategy = %q, %v", strategy, err)
	}

	if err := ChangeStrategy(3); err != nil {
		t.Fatal(err)
	}
	config, _ = os.ReadFile(filepath.Join(dir, "config"))
	if strings.Contains(string(config), "--name=general (ALT10)") || !strings.Contains(string(config), "--name=general (ALT2)") {
		t.Fatalf("not replaced:\n%s", config)
	}
	if strategy, err := CurrentStrategy(); err != nil || strategy != "general (ALT2)" {
		t.Fatalf("current strategy = %q, %v", strategy, err)
	}
}

func TestParameters(t *testing.T) {
	dir := t.TempDir()
	hostlists := filepath.Join(dir, "hostlists")
	if err := os.MkdirAll(hostlists, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ZAPRET_DIR", dir)

	if mode, err := YouTubeWS(); err != nil || mode != defaultYouTubeWS {
		t.Fatalf("default YouTube WS = %q, %v", mode, err)
	}
	if err := SetYouTubeWS("ws-fake"); err != nil {
		t.Fatal(err)
	}
	if mode, _ := YouTubeWS(); mode != "ws-fake" {
		t.Fatalf("YouTube WS = %q", mode)
	}
	if err := SetYouTubeWS("bad"); err == nil {
		t.Fatal("invalid YouTube WS mode accepted")
	}

	if mode, err := GameFilter(); err != nil || mode != "off" {
		t.Fatalf("default game filter = %q, %v", mode, err)
	}
	if err := SetGameFilter("tcp"); err != nil {
		t.Fatal(err)
	}
	if mode, _ := GameFilter(); mode != "tcp" {
		t.Fatalf("game filter = %q", mode)
	}
	if err := SetGameFilter("off"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(hostlists, gameFilterFile)); !os.IsNotExist(err) {
		t.Fatal("game filter file not removed")
	}

	ipsetPath := filepath.Join(hostlists, ipsetFile)
	if err := os.WriteFile(ipsetPath, []byte("1.1.1.1\n2.2.2.2\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if mode, _ := IPSet(); mode != "loaded" {
		t.Fatalf("IPSet = %q", mode)
	}
	if err := SetIPSet("none"); err != nil {
		t.Fatal(err)
	}
	if mode, _ := IPSet(); mode != "none" {
		t.Fatalf("IPSet = %q", mode)
	}
	if _, err := os.Stat(ipsetPath + ".backup"); err != nil {
		t.Fatal("ipset backup not created")
	}
	if err := SetIPSet("loaded"); err != nil {
		t.Fatal(err)
	}
	if mode, _ := IPSet(); mode != "loaded" {
		t.Fatalf("IPSet = %q", mode)
	}
	if _, err := os.Stat(ipsetPath + ".backup"); !os.IsNotExist(err) {
		t.Fatal("ipset backup not removed")
	}
	if err := SetIPSet("any"); err != nil {
		t.Fatal(err)
	}
	if mode, _ := IPSet(); mode != "any" {
		t.Fatalf("IPSet = %q", mode)
	}
}
