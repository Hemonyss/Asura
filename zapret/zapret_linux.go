package zapret

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func zapretDir() (string, error) {
	if dir := os.Getenv("ZAPRET_DIR"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "zapret"), nil
}

func AvailableStrategies() ([]string, error) {
	root, err := zapretDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(filepath.Join(root, "strategies"))
	if err != nil {
		return nil, err
	}

	var names []string
	for _, entry := range entries {
		if entry.Name() != "config.base" && !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}

	key := regexp.MustCompile(`([0-9])\)$`)
	sort.SliceStable(names, func(i, j int) bool {
		return key.ReplaceAllString(names[i], "0$1)") < key.ReplaceAllString(names[j], "0$1)")
	})
	return names, nil
}

func ChangeStrategy(num int) error {
	strategies, err := AvailableStrategies()
	if err != nil {
		return err
	}
	if num < 1 || num > len(strategies) {
		return fmt.Errorf("strategy %d not found", num)
	}

	root, err := zapretDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "strategies")
	config := filepath.Join(root, "config")

	strategy, err := os.ReadFile(filepath.Join(dir, strategies[num-1]))
	if err != nil {
		return err
	}
	body := afterFirstLine(string(strategy))

	var next string
	if strings.HasPrefix(string(strategy), "# [old]") {
		next = string(strategy)
	} else if current, err := os.ReadFile(config); err == nil && strings.Contains(string(current), `NFQWS2_OPT="`) {
		next = replaceOpt(string(current), body)
		next = replaceFirstLine(next, "# "+strategies[num-1])
	} else {
		base, err := os.ReadFile(filepath.Join(dir, "config.base"))
		if err != nil {
			return err
		}
		next = "# " + strategies[num-1] + "\n\n" + strings.Replace(string(base), "#NFQWS2_OPT=\n", body, 1)
	}

	if !strings.Contains(next, `NFQWS2_OPT="`) {
		return fmt.Errorf("%s: no NFQWS2_OPT", strategies[num-1])
	}

	tmp := config + ".tmp"
	if err := os.WriteFile(tmp, []byte(next), 0644); err != nil {
		return err
	}
	if err := validateConfig(tmp); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, config)
}

func afterFirstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[i+1:]
	}
	return ""
}

func replaceFirstLine(s, line string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return line + s[i:]
	}
	return line
}

func replaceOpt(config, body string) string {
	var b strings.Builder
	replaced, skipping := false, false
	for _, line := range strings.SplitAfter(config, "\n") {
		if !replaced && strings.HasPrefix(line, `NFQWS2_OPT="`) {
			b.WriteString(body)
			replaced, skipping = true, true
			continue
		}
		if skipping {
			if strings.TrimRight(line, "\r\n") == `"` {
				skipping = false
			}
			continue
		}
		b.WriteString(line)
	}
	return b.String()
}

func validateConfig(config string) error {
	root, err := zapretDir()
	if err != nil {
		return err
	}
	engine := filepath.Join(root, "zapret2")
	cmd := exec.Command("bash", "-c", `
export ZAPRET_BASE="$1"
. "$2"
"$1/nfq2/nfqws2" --dry-run --qnum=300 \
  --lua-init=@"$1/lua/zapret-lib.lua" \
  --lua-init=@"$1/lua/zapret-antidpi.lua" \
  --lua-init=@"$1/lua/zapret-auto.lua" $NFQWS2_OPT
`, "bash", engine, config)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "command line parameters verified") {
		return fmt.Errorf("strategy check failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
