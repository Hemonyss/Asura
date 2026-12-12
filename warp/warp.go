package warp

import (
	"bufio"
	"os"
	"os/exec"
)

func FixExcludes() (int, error) {
	h, err := os.Open("warp-exclude.txt")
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
		set[loaded.Text()] = struct{}{}
	}
	if err := loaded.Err(); err != nil {
		return 0, err
	}

	fixed := 0
	first := true
	for file.Scan() {
		if first {
			first = false
			continue
		}

		text := file.Text()
		if _, ok := set[text]; !ok {
			cmd = exec.Command("warp-cli", "tunnel", "host", "add", text)

			if err := cmd.Start(); err != nil {
				return fixed, err
			}

			fixed++
		}
	}

	return fixed, file.Err()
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

func ChangeMode(mode string) error {
	cmd := exec.Command("warp-cli", "mode", mode)

	if err := cmd.Start(); err != nil {
		return err
	}

	return nil
}
