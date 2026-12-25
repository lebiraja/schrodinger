package main

import "strings"

// Commands that install everything Schrodinger needs, by the ID in /etc/os-release. Keep them
// the same as in docs/install.md.
var packageCommands = map[string]string{
	"debian": "sudo apt install xz-utils xdg-utils xvfb fonts-liberation libx11-6 libxext6 libxrender1 libxcursor1 libxrandr2 libxi6 libxfixes3 libxcomposite1 libfreetype6 libfontconfig1 libgnutls30 libgl1 libegl1",
	"fedora": "sudo dnf install xz xdg-utils xorg-x11-server-Xvfb liberation-sans-fonts libX11 libXext libXrender libXcursor libXrandr libXi libXfixes libXcomposite freetype fontconfig gnutls mesa-libGL mesa-libEGL",
	"arch":   "sudo pacman -S --needed xz xdg-utils xorg-server-xvfb ttf-liberation libx11 libxext libxrender libxcursor libxrandr libxi libxfixes libxcomposite freetype2 fontconfig gnutls libglvnd",
	"suse":   "sudo zypper install xz xdg-utils xvfb-run liberation-fonts libX11-6 libXext6 libXrender1 libXcursor1 libXrandr2 libXi6 libXfixes3 libXcomposite1 libfreetype6 libfontconfig1 libgnutls30 Mesa-libGL1 Mesa-libEGL1",
}

// packageCommand finds the command for this distribution or for one it's based on.
func packageCommand(osRelease string) string {
	values := map[string]string{}
	for line := range strings.Lines(osRelease) {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		values[key] = strings.Trim(value, `"'`)
	}
	for _, id := range strings.Fields(values["ID"] + " " + values["ID_LIKE"]) {
		if command := packageCommands[id]; command != "" {
			return command
		}
	}
	return ""
}
