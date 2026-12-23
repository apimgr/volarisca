// Package banner builds the server's lines for the shared startup renderer.
package banner

import (
	"net"
	"os"
	"strings"

	commonbanner "github.com/apimgr/volarisca/src/common/banner"
	"github.com/apimgr/volarisca/src/common/display"
	"github.com/apimgr/volarisca/src/common/i18n"
	"github.com/apimgr/volarisca/src/common/terminal"
)

type ServerBannerInfo struct {
	AppName         string
	Version         string
	AppMode         string
	StartupDatetime string
	URLs            []string
	RunningUser     string
	RunningGroup    string
	GlobalIP        string
	ListenerPort    string
	SMTPAddress     string
	SMTPPort        string
	OnionURL        string
	I2PURL          string
	AdminToken      string
	ForceColor      *bool
	ConfigColor     *bool
	ConfigEmoji     *bool
	Lang            string
}

func bannerGroups(info ServerBannerInfo) [][]commonbanner.Line {
	translate := func(key string) string {
		value := i18n.TranslateText(info.Lang, key)
		if value == key {
			return key
		}
		return value
	}
	iconLine := func(icon, text string) commonbanner.Line {
		return commonbanner.Line{Icon: icon, Plain: text}
	}
	modeIcon := "🔒"
	if strings.HasPrefix(info.AppMode, "development") {
		modeIcon = "🔧"
	}
	groups := [][]commonbanner.Line{
		{{Plain: info.AppName + ": " + info.Version, Fancy: "🚀 " + info.AppName + ": 📦 " + info.Version}},
		{iconLine(modeIcon, strings.ToLower(translate("cli.running_in_mode_label"))+": "+info.AppMode)},
		{iconLine("👤", strings.ToLower(translate("cli.banner_running_as_label"))+": "+strings.TrimSpace(info.RunningUser+" "+info.RunningGroup))},
	}
	if info.GlobalIP != "" && info.ListenerPort != "" {
		groups = append(groups, []commonbanner.Line{iconLine("📡", strings.ToLower(translate("cli.banner_listening_label"))+": "+net.JoinHostPort(info.GlobalIP, info.ListenerPort))})
	}
	var overlays []commonbanner.Line
	for _, overlay := range []struct{ icon, value string }{
		{"🧅", info.OnionURL},
		{"🔗", info.I2PURL},
	} {
		if overlay.value != "" {
			overlays = append(overlays, iconLine(overlay.icon, overlay.value))
		}
	}
	if len(overlays) > 0 {
		groups = append(groups, overlays)
	}
	if info.SMTPAddress != "" && info.SMTPPort != "" {
		groups = append(groups, []commonbanner.Line{iconLine("📧", strings.ToLower(translate("cli.banner_smtp_label"))+": "+net.JoinHostPort(info.SMTPAddress, info.SMTPPort))})
	}
	for _, address := range info.URLs {
		groups = append(groups, []commonbanner.Line{iconLine("🌐", address)})
	}
	if info.AdminToken != "" {
		groups = append(groups, []commonbanner.Line{iconLine("🔑", strings.ToLower(translate("cli.banner_admin_token_label"))+": "+info.AdminToken+" ("+translate("cli.banner_shown_once")+")")})
	}
	groups = append(groups, []commonbanner.Line{iconLine("✅", strings.ToLower(translate("cli.banner_started_label"))+" "+info.StartupDatetime)})
	return groups
}

func makeBanner(info ServerBannerInfo) commonbanner.Banner {
	if info.AppName == "" {
		info.AppName = "volarisca"
	}
	if info.Version == "" {
		info.Version = "unknown"
	}
	micro := info.AppName
	microURL := ""
	if len(info.URLs) > 0 {
		microURL = info.URLs[0]
		micro += " " + microURL
	}
	var microAfter []string
	if info.AdminToken != "" {
		microAfter = append(microAfter, info.AdminToken)
	}
	return commonbanner.Banner{
		Groups: bannerGroups(info), Micro: micro, MicroName: info.AppName, MicroURL: microURL, MicroAfter: microAfter,
		ForceColor: info.ForceColor, ConfigColor: info.ConfigColor, ConfigEmoji: info.ConfigEmoji,
	}
}

func RenderServerStartupBanner(info ServerBannerInfo) string {
	return commonbanner.Render(makeBanner(info))
}

func renderServerStartupBanner(info ServerBannerInfo, size terminal.TerminalSize, env display.DisplayEnv) string {
	return commonbanner.RenderFor(makeBanner(info), size, env, os.Getenv("NO_COLOR"))
}

func PrintServerStartupBanner(info ServerBannerInfo) error {
	return commonbanner.Print(makeBanner(info))
}
