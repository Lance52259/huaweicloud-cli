// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2025. All rights reserved.
package util

import (
	"fmt"
	"io"
	"os"
	"runtime"
)

const (
	betaEnv  = "beta"
	gammaEnv = "gamma"
)

const (
	cnStation     = "cn"     // 华为云中国站
	g42Station    = "g42"    // G42云
	eCloudStation = "ecloud" // 移动云
	caeStation    = "cae"    // 马电云
	intlStation   = "intl"   // 华为云国际站
	europeStation = "europe" // 华为云欧洲站
	feStation     = "fe"     // 法电云
	cloudStation  = "cloud"  // 俄电云
	pCloudStation = "pcloud" // M云
)

var (
	// NoIamServiceStation 未上线IAM服务，需使用IAM默认endpoint的站点
	NoIamServiceStation = []string{g42Station, caeStation, europeStation, eCloudStation, feStation, cloudStation, pCloudStation}

	// ChangeSupportUrlStation 支持双语support文档，需要按用户设置语言切换URL的站点
	ChangeSupportUrlStation = []string{g42Station, caeStation, intlStation, feStation}

	// SupportObsStation 支持OBS服务的站点
	SupportObsStation = []string{cnStation, g42Station, intlStation}

	// DefaultOfflineStation 默认为离线模式的站点
	DefaultOfflineStation = []string{intlStation}

	// SupportTemplateStation 支持template命令的站点
	SupportTemplateStation = []string{cnStation}

	// SupportGMStation 支持国密算法的站点
	SupportGMStation = []string{cnStation}

	// SupportDowngradeStation 支持服务降级的站点
	SupportDowngradeStation = []string{cnStation, intlStation}

	// SupportAPIDiagnosisStation 支持API诊断的站点
	SupportAPIDiagnosisStation = []string{cnStation, intlStation}

	// SupportV2GroupsStation 支持V2版本Groups接口的站点
	SupportV2GroupsStation = []string{cnStation, intlStation}

	// NeedCheckUrlStation 需要校验URL的协议与地址的站点
	NeedCheckUrlStation = []string{cnStation, intlStation}

	// NoSupportAccountStation 不支持用户名密码方式认证的站点
	NoSupportAccountStation = []string{eCloudStation}

	// NoShowPkiTokenStation 不展示用户名密码、token、委托方式认证的站点
	NoShowPkiTokenStation = []string{cnStation, intlStation, g42Station}

	// SupportSsoStation 支持SSO登录的站点
	SupportSsoStation = []string{g42Station, cnStation, intlStation}

	// NeedRecordStation 记录用户执行命令的站点
	NeedRecordStation = []string{cnStation, intlStation}

	// NoNeedCopyrightStation 不打印Copyright的站点
	NoNeedCopyrightStation = []string{cloudStation, pCloudStation}

	// NoNeedAgreePrivacyStatementStation 不涉及隐私声明的站点
	NoNeedAgreePrivacyStatementStation = []string{pCloudStation}

	// OnLineYearMap 定义不同站点的上线年份，供Copyright使用
	OnLineYearMap = map[string]int{
		cnStation:     2020,
		intlStation:   2020,
		g42Station:    2022,
		eCloudStation: 2022,
		caeStation:    2022,
		europeStation: 2023,
		feStation:     2023,
	}

	// UserAgentMap 定义不同站点的UserAgent
	UserAgentMap = map[string]string{
		cnStation:     fmt.Sprintf("HCloud-CLI/%s", CliVersion),
		intlStation:   fmt.Sprintf("HCloud-CLI/%s", CliVersion),
		europeStation: fmt.Sprintf("HCloud-CLI/%s", CliVersion),
		g42Station:    fmt.Sprintf("G42Cloud-CLI/%s", CliVersion),
		eCloudStation: fmt.Sprintf("ECloud-CLI/%s", CliVersion),
		caeStation:    fmt.Sprintf("CaeCloud-CLI/%s", CliVersion),
		feStation:     fmt.Sprintf("FECloud-CLI/%s", CliVersion),
		cloudStation:  fmt.Sprintf("Cloud-CLI/%s", CliVersion),
		pCloudStation: fmt.Sprintf("PCloud-CLI/%s", CliVersion),
	}

	// PackageNamePrefixMap 定义不同站点的包名的前缀
	PackageNamePrefixMap = map[string]string{
		cnStation:     "huaweicloud",
		intlStation:   "huaweicloud",
		europeStation: "huaweicloud",
		g42Station:    "g42cloud",
		eCloudStation: "ecloud",
		caeStation:    "caecloud",
		feStation:     "fecloud",
		cloudStation:  "cloud",
		pCloudStation: "pcloud",
	}

	// CLiNameMap 定义不同站点的cli名称
	CLiNameMap = map[string]string{
		cnStation:     "KooCLI",
		intlStation:   "KooCLI",
		europeStation: "KooCLI",
		g42Station:    "G42Cloud CLI",
		eCloudStation: "ECLI",
		caeStation:    "CaeCLI",
		feStation:     "FE CLI",
		cloudStation:  "Cloud CLI",
		pCloudStation: "CLI",
	}

	// CLiShortNameMap 定义不同站点的cli短名
	CLiShortNameMap = map[string]string{
		cnStation:     "hcloud",
		intlStation:   "hcloud",
		europeStation: "hcloud",
		g42Station:    "g42",
		eCloudStation: "ecloud",
		caeStation:    "cae",
		feStation:     "fe",
		cloudStation:  "cloud",
		pCloudStation: "pcloud",
	}

	// PrintLogoFuncMap 不同站点打印LOGO
	PrintLogoFuncMap = map[string]func(io.Writer){
		cnStation:     printCLILogo,
		intlStation:   printCLILogo,
		europeStation: printCLILogo,
		g42Station:    printG42Logo,
		eCloudStation: printECloudLogo,
		caeStation:    printCaeLogo,
		feStation:     printFeLogo,
		cloudStation:  printCloudLogo,
		pCloudStation: printPCloudLogo,
	}

	// SupportDocUrlMap 定义不同站点的文档地址
	SupportDocUrlMap = map[supportDocUsage]supportDocument{
		HomeSupport: {
			cnStation:     "/productdesc-hcli/hcli_01.html",
			intlStation:   "/productdesc-hcli/hcli_01.html",
			europeStation: "/productdesc-hcli/hcli_01.html",
			g42Station:    "/hcli_01.html",
			eCloudStation: "/61776",
			caeStation:    "/hcli_01.html",
			feStation:     "/hcli_01.html",
			cloudStation:  "/hcli_01.html",
			pCloudStation: "/hcli_01.html",
		},
		DownloadSupport: {
			cnStation:     "/qs-hcli/hcli_02_003.html",
			intlStation:   "/qs-hcli/hcli_02_003.html",
			europeStation: "/qs-hcli/hcli_02_003.html",
			g42Station:    "/hcli_02_003.html",
			eCloudStation: "/61781",
			caeStation:    "/hcli_02_003.html",
			feStation:     "/hcli_02_003.html",
			cloudStation:  "/hcli_02_003.html",
			pCloudStation: "/hcli_02_003.html",
		},
		JsonInputSupport: {
			cnStation:     "/usermanual-hcli/hcli_05_12.html",
			intlStation:   "/usermanual-hcli/hcli_05_12.html",
			europeStation: "/usermanual-hcli/hcli_05_12.html",
			g42Station:    "/hcli_05_12.html",
			eCloudStation: "/61955",
			caeStation:    "/hcli_05_12.html",
			feStation:     "/hcli_05_12.html",
			cloudStation:  "/hcli_05_12.html",
			pCloudStation: "/hcli_05_12.html",
		},
		AuthSupport: {
			cnStation:     "/usermanual-hcli/hcli_09.html",
			intlStation:   "/usermanual-hcli/hcli_09.html",
			europeStation: "/usermanual-hcli/hcli_09.html",
			g42Station:    "/hcli_09.html",
			eCloudStation: "/61970",
			caeStation:    "/hcli_09.html",
			feStation:     "/hcli_09.html",
			cloudStation:  "/hcli_09.html",
			pCloudStation: "/hcli_09.html",
		},
	}
)

// IsCnStation 返回是否为华为云中国站环境
func IsCnStation() bool {
	return Station == cnStation
}

// IsPCloudStation 返回是否为AX云环境
func IsPCloudStation() bool {
	return Station == pCloudStation
}

// IsCloudStation 返回是否为俄电环境
func IsCloudStation() bool {
	return Station == cloudStation
}

// IsBetaEnvironment 判断是否为beta环境
func IsBetaEnvironment() bool {
	return Environment == betaEnv
}

// IsGammaEnvironment 判断是否为gamma环境
func IsGammaEnvironment() bool {
	return Environment == gammaEnv
}

// CheckCloudShell 检查是否为cloud shell环境
func CheckCloudShell() bool {
	return os.Getenv(specialEnvFlag) == cloudShellValue
}

// CheckHcloudToolkit 检查是否为hcloud toolkit环境
func CheckHcloudToolkit() bool {
	return os.Getenv(specialEnvFlag) == hcloudToolkitValue
}

// IsWindows 判断是否是windows系统
func IsWindows() bool {
	return runtime.GOOS == "windows"
}

// IsMacOS 判断是否是mac系统
func IsMacOS() bool {
	return runtime.GOOS == "darwin"
}

// GetPrivacyStatementMessage 定义同意隐私声明的文字描述
func GetPrivacyStatementMessage() string {
	switch Station {
	case cnStation, intlStation:
		return GetMessageWithThreeParam(MSG_FIRST_TIME_NETWORK_PROMPT_TIPS, CliName, GetMessage(MSG_PRIVACY_STATEMENT_FOR_HCLOUD_TIPS), PrivacyStatementUrl)
	case g42Station:
		return GetMessageWithThreeParam(MSG_FIRST_TIME_NETWORK_PROMPT_TIPS, CliName, GetMessage(MSG_PRIVACY_STATEMENT_FOR_G42_TIPS), PrivacyStatementUrl)
	case eCloudStation:
		return GetMessageWithThreeParam(MSG_FIRST_TIME_NETWORK_PROMPT_TIPS, CliName, GetMessage(MSG_PRIVACY_STATEMENT_FOR_ECLOUD_TIPS), PrivacyStatementUrl)
	case caeStation:
		return GetMessageWithThreeParam(MSG_FIRST_TIME_NETWORK_PROMPT_TIPS, CliName, GetMessage(MSG_PRIVACY_STATEMENT_FOR_CAE_TIPS), PrivacyStatementUrl)
	case europeStation:
		return GetMessageWithThreeParam(MSG_FIRST_TIME_NETWORK_PROMPT_TIPS, CliName, GetMessage(MSG_PRIVACY_STATEMENT_FOR_DEFAULT_TIPS), PrivacyStatementUrl)
	case feStation:
		return GetMessageWithThreeParam(MSG_FIRST_TIME_NETWORK_PROMPT_TIPS, CliName, GetMessage(MSG_PRIVACY_STATEMENT_FOR_FE_TIPS), PrivacyStatementUrl)
	case pCloudStation:
		// AX云无需同意隐私声明
		return NullString
	default:
		return GetMessageWithThreeParam(MSG_FIRST_TIME_NETWORK_PROMPT_TIPS, CliName, GetMessage(MSG_PRIVACY_STATEMENT_FOR_DEFAULT_TIPS), PrivacyStatementUrl)
	}
}

func printCLILogo(write io.Writer) {
	WritePrint(write, "%s\n", " _   __             ___ _    _____")
	WritePrint(write, "%s\n", "| | / / ___   ___  / __| |  |_ _ _|")
	WritePrint(write, "%s\n", "| |/ / / _ \\ / _ \\| /  | |    | |")
	WritePrint(write, "%s\n", "| |\\ \\( (_) | (_) ) \\__| |__ _|_|_")
	WritePrint(write, "%s\n\n", "|_| \\_\\\\___/ \\___/ \\___|____|_____|")
	WritePrint(write, "%s\n\n", "Welcome to KooCLI!")
}

func printG42Logo(write io.Writer) {
	WritePrint(write, "%s\n", "  ____ _  _  ____   ____ _                 _    ____ _     ___ ")
	WritePrint(write, "%s\n", " / ___| || ||___ \\ / ___| | ___  _   _  __| |  / ___| |   |_ _|")
	WritePrint(write, "%s\n", "| |  _| || |_ __) | |   | |/ _ \\| | | |/ _` | | |   | |    | |")
	WritePrint(write, "%s\n", "| |_| |__   _/ __/| |___| | (_) | |_| | (_| | | |___| |___ | |")
	WritePrint(write, "%s\n\n", " \\____|  |_||_____|\\____|_|\\___/ \\__,_|\\__,_|  \\____|_____|___|")
	WritePrint(write, "%s\n\n", "Welcome to G42Cloud CLI!")

}

func printECloudLogo(write io.Writer) {
	WritePrint(write, "%s\n", " ___ ___ _    ___ ")
	WritePrint(write, "%s\n", "| __/ __| |  |_ _|")
	WritePrint(write, "%s\n", "| _| (__| |__ | | ")
	WritePrint(write, "%s\n\n", "|___\\___|____|___|")
	WritePrint(write, "%s\n\n", "Welcome to ECLI!")
}

func printCaeLogo(write io.Writer) {
	WritePrint(write, "%s\n", "   ___           ___ _    ___ ")
	WritePrint(write, "%s\n", "  / __|__ _ ___ / __| |  |_ _|")
	WritePrint(write, "%s\n", " | (__/ _` / -_) (__| |__ | | ")
	WritePrint(write, "%s\n\n", "  \\___\\__,_\\___|\\___|____|___|")
	WritePrint(write, "%s\n\n", "Welcome to CaeCLI!")
}

func printFeLogo(write io.Writer) {
	WritePrint(write, "%s\n", " ___ ___    ___ _    ___")
	WritePrint(write, "%s\n", "| __| __|  / __| |  |_ _|")
	WritePrint(write, "%s\n", "| _|| _|  | (__| |__ | |")
	WritePrint(write, "%s\n\n", "|_| |___|  \\___|____|___|")
	WritePrint(write, "%s\n\n", "Welcome to FE CLI!")
}

func printCloudLogo(write io.Writer) {
	WritePrint(write, "%s\n", "   ___ _             _    ___ _    ___ ")
	WritePrint(write, "%s\n", "  / __| |___ _  _ __| |  / __| |  |_ _|")
	WritePrint(write, "%s\n", " | (__| / _ \\ || / _` | | (__| |__ | | ")
	WritePrint(write, "%s\n", "  \\___|_\\___/\\_,_\\__,_|  \\___|____|___|\n")
	WritePrint(write, "%s\n\n", "Welcome to Cloud CLI!")
}

func printPCloudLogo(write io.Writer) {
	WritePrint(write, "%s\n", "  ___             _ _     ___ _    ___ ")
	WritePrint(write, "%s\n", " | _ \\__ _ _ _ __| (_)___/ __| |  |_ _|")
	WritePrint(write, "%s\n", " |  _/ _` | '_/ _` | (_-< (__| |__ | |")
	WritePrint(write, "%s\n", " |_| \\__,_|_| \\__,_|_/__/\\___|____|___|\n")
	WritePrint(write, "%s\n\n", "Welcome to CLI!")
}
