package warp

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"sort"
	"strings"

	"asura/config"
)

// excludesName is the host list file inside the config directory.
const excludesName = "warp-exclude.txt"

// ExcludePath returns the path of the host list file.
func ExcludePath() (string, error) {
	return config.Path(excludesName)
}

// LoadExcludes returns the host list; a missing file reads as empty.
func LoadExcludes() (string, error) {
	path, err := ExcludePath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// SaveExcludes replaces the host list.
func SaveExcludes(text string) error {
	path, err := ExcludePath()
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

func FixExcludes() (int, error) {
	path, err := ExcludePath()
	if err != nil {
		return 0, err
	}
	h, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer h.Close()

	file := bufio.NewScanner(h)

	cmd := exec.Command("warp-cli", "tunnel", "host", "list")

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return 0, err
	}

	if err := cmd.Start(); err != nil {
		return 0, err
	}

	set := make(map[string]struct{})
	loaded := bufio.NewScanner(stdout)
	for loaded.Scan() {
		host := parseHost(loaded.Text())
		if host == "" {
			continue
		}
		set[host] = struct{}{}
	}
	if err := loaded.Err(); err != nil {
		return 0, err
	}
	if err := cmd.Wait(); err != nil {
		return 0, err
	}

	fixed := 0
	wanted := make(map[string]struct{})
	for file.Scan() {
		text := parseHost(file.Text())
		if text == "" {
			continue
		}

		wanted[text] = struct{}{}
		if _, ok := set[text]; !ok {
			cmd = exec.Command("warp-cli", "tunnel", "host", "add", text)

			if err := cmd.Run(); err != nil {
				return fixed, err
			}

			set[text] = struct{}{}
			fixed++
		}
	}
	if err := file.Err(); err != nil {
		return fixed, err
	}

	var extra []string
	for host := range set {
		if _, ok := wanted[host]; !ok {
			extra = append(extra, host)
		}
	}
	sort.Strings(extra)

	for _, host := range extra {
		cmd = exec.Command("warp-cli", "tunnel", "host", "remove", host)

		if err := cmd.Run(); err != nil {
			return fixed, err
		}

		fixed++
	}

	return fixed, nil
}

func parseHost(line string) string {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasSuffix(line, ":") {
		return ""
	}

	fields := strings.Fields(line)
	return fields[0]
}

func StartWarp() error {
	cmd := exec.Command("warp-cli", "connect")

	if err := cmd.Start(); err != nil {
		return err
	}

	return nil
}

func StopWarp() error {
	cmd := exec.Command("warp-cli", "disconnect")

	if err := cmd.Start(); err != nil {
		return err
	}

	return nil
}

func RestartWarp() error {
	if err := StopWarp(); err != nil {
		return err
	}

	if err := StartWarp(); err != nil {
		return err
	}

	return nil
}

// CurrentMode returns the client's current operating mode in the form
// accepted by ChangeMode, for example "warp+doh".
func CurrentMode() (string, error) {
	out, err := exec.Command("warp-cli", "--json", "settings").Output()
	if err != nil {
		return "", err
	}
	return parseMode(out)
}

func parseMode(data []byte) (string, error) {
	var reply struct {
		Settings struct {
			OperationMode string `json:"operation_mode"`
		} `json:"settings"`
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		return "", err
	}
	if reply.Settings.OperationMode == "" {
		return "", errors.New("warp-cli returned an empty operation mode")
	}
	return reply.Settings.OperationMode, nil
}

func ChangeMode(mode string) error {
	cmd := exec.Command("warp-cli", "mode", mode)

	if err := cmd.Start(); err != nil {
		return err
	}

	return nil
}
