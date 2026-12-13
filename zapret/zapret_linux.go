package zapret

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	defaultYouTubeWS = "ws-disorder"
	ipsetNoneValue   = "203.0.113.113/32"
	youtubeWSFile    = ".youtube_ws.enabled"
	gameFilterFile   = ".game_filter.enabled"
	ipsetFile        = "ipset-all.txt"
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

// CurrentStrategy returns the strategy applied in config.
// ChangeStrategy writes its name as the "# <name>" first line.
func CurrentStrategy() (string, error) {
	root, err := zapretDir()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(root, "config"))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	line, _, _ := strings.Cut(string(data), "\n")
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "#")), nil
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

func statePath(name string) (string, error) {
	root, err := zapretDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "hostlists", name), nil
}

func writeState(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func YouTubeWS() (string, error) {
	path, err := statePath(youtubeWSFile)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaultYouTubeWS, nil
	}
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if mode, ok := strings.CutPrefix(strings.TrimSpace(line), "mode="); ok && mode != "" {
			return mode, nil
		}
	}
	return defaultYouTubeWS, nil
}

func SetYouTubeWS(mode string) error {
	switch mode {
	case "disabled", "ws-disorder", "ws-disorder2", "ws-fake":
	default:
		return fmt.Errorf("unknown YouTube WS mode %q", mode)
	}
	path, err := statePath(youtubeWSFile)
	if err != nil {
		return err
	}
	if err := writeState(path, []byte("mode="+mode+"\n")); err != nil {
		return err
	}
	return RestartService()
}

func GameFilter() (string, error) {
	path, err := statePath(gameFilterFile)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "off", nil
	}
	if err != nil {
		return "", err
	}
	if mode := strings.TrimSpace(string(data)); mode != "" {
		return mode, nil
	}
	return "off", nil
}

func SetGameFilter(mode string) error {
	path, err := statePath(gameFilterFile)
	if err != nil {
		return err
	}
	if mode == "" || mode == "off" {
		if err := os.Remove(path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		return RestartService()
	}
	switch mode {
	case "all", "tcp", "udp":
	default:
		return fmt.Errorf("unknown game filter mode %q", mode)
	}
	if err := writeState(path, []byte(mode+"\n")); err != nil {
		return err
	}
	return RestartService()
}

func IPSet() (string, error) {
	path, err := statePath(ipsetFile)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "any", nil
	}
	if err != nil {
		return "", err
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	switch {
	case len(lines) == 0:
		return "any", nil
	case len(lines) == 1 && lines[0] == ipsetNoneValue:
		return "none", nil
	default:
		return "loaded", nil
	}
}

func SetIPSet(mode string) error {
	path, err := statePath(ipsetFile)
	if err != nil {
		return err
	}
	current, err := IPSet()
	if err != nil {
		return err
	}
	if current == mode {
		return nil
	}

	backup := path + ".backup"
	switch mode {
	case "any", "none":
		if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
			data, err := os.ReadFile(path)
			if err == nil {
				if err := writeState(backup, data); err != nil {
					return err
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		} else if err != nil {
			return err
		}
		value := ""
		if mode == "none" {
			value = ipsetNoneValue + "\n"
		}
		if err := writeState(path, []byte(value)); err != nil {
			return err
		}
	case "loaded":
		data, err := os.ReadFile(backup)
		if err != nil {
			return fmt.Errorf("no ipset backup: %w", err)
		}
		if err := writeState(path, data); err != nil {
			return err
		}
		os.Remove(backup)
	default:
		return fmt.Errorf("unknown IPSet mode %q", mode)
	}
	return RestartService()
}

func RestartService() error {
	switch serviceManager() {
	case "systemd":
		return runElevated("systemctl", "restart", "zapret")
	case "openrc":
		return runElevated("rc-service", "zapret", "restart")
	case "dinit":
		return runElevated("dinitctl", "restart", "zapret")
	case "runit":
		return runElevated("sv", "restart", "zapret")
	case "s6":
		if err := runElevated("s6-rc", "-d", "change", "zapret"); err != nil {
			return err
		}
		return runElevated("s6-rc", "-u", "change", "zapret")
	case "slackware":
		return runElevated("/etc/rc.d/rc.zapret", "restart")
	case "sysvinit":
		return runElevated("service", "zapret", "restart")
	default:
		return errors.New("zapret service not found")
	}
}

func serviceManager() string {
	switch {
	case commandExists("systemctl") && commandOutput("systemctl", "list-unit-files", "zapret.service", "--no-legend") != "":
		return "systemd"
	case commandExists("rc-service") && (fileExists("/etc/init.d/zapret") || commandSucceeds("rc-service", "zapret", "status")):
		return "openrc"
	case commandExists("dinitctl") && (fileExists("/etc/dinit.d/zapret") || fileExists("/usr/lib/dinit.d/zapret")):
		return "dinit"
	case commandExists("sv") && (fileExists("/var/service/zapret") || fileExists("/etc/service/zapret") || fileExists("/etc/sv/zapret")):
		return "runit"
	case commandExists("s6-rc") && (strings.Contains(commandOutput("s6-rc", "-a", "list"), "zapret") || fileExists("/etc/s6/adminsv/zapret")):
		return "s6"
	case fileExists("/etc/rc.d/rc.zapret"):
		return "slackware"
	case commandExists("service") && (fileExists("/etc/init.d/zapret") || commandSucceeds("service", "zapret", "status")):
		return "sysvinit"
	}
	return ""
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func commandOutput(name string, args ...string) string {
	out, _ := exec.Command(name, args...).Output()
	return string(out)
}

func commandSucceeds(name string, args ...string) bool {
	return exec.Command(name, args...).Run() == nil
}

// graphical is set by the GUI: elevation goes through polkit, not the terminal.
var graphical bool

// UseGraphicalElevation makes privileged commands ask through the desktop
// polkit agent (pkexec) instead of a terminal.
func UseGraphicalElevation() { graphical = true }

func runElevated(name string, args ...string) error {
	if os.Geteuid() == 0 {
		return runCommand(name, args...)
	}
	if graphical && commandExists("pkexec") {
		return runNoInput("pkexec", append([]string{name}, args...)...)
	}
	for _, elevator := range []string{"doas", "sudo-rs", "sudo", "run0"} {
		if commandExists(elevator) {
			return runCommand(elevator, append([]string{name}, args...)...)
		}
	}
	return errors.New("no privilege escalation tool found")
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	return finish(cmd)
}

// runNoInput runs cmd without stdin so it cannot block on a terminal prompt.
func runNoInput(name string, args ...string) error {
	return finish(exec.Command(name, args...))
}

func finish(cmd *exec.Cmd) error {
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
