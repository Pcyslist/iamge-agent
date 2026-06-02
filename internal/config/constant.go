package config

var (
	HeaderXToken          = []string{"x-imagecloud-token", "x-token"}
	HeaderXTraceID        = []string{"x-imagecloud-trace-id", "x-trace-id"}
	HeaderXTimeZone       = []string{"x-imagecloud-time-zone", "time_zone"}
	HeaderXUDID           = []string{"x-imagecloud-udid", "x-udid", "android_id"}
	HeaderXSysVersion     = []string{"x-imagecloud-sys-version", "x-sys-version"}
	HeaderXAppPkg         = []string{"x-imagecloud-app-pkg", "x-app-pkg"}
	HeaderXAppVersion     = []string{"x-imagecloud-app-version", "x-app-version"}
	HeaderXDeviceModel    = []string{"x-imagecloud-device-model", "x-device-model"}
	HeaderXDeviceType     = []string{"x-imagecloud-device-type", "x-device-type"}
	HeaderXIssueCountry   = []string{"x-imagecloud-issue-country", "issue_country"}
	HeaderXDisplayVersion = []string{"x-imagecloud-display-version"}
	HeaderXSecurityExpire = []string{"x-imagecloud-security-expire", "X-Security-Expire", "x-security-expire"}
	HeaderXSecuritySign   = []string{"x-imagecloud-security-signature", "X-Security-Signature", "x-security-signature"}

	HeaderXMock     = "x-imagecloud-mock"
	HeaderXFuncTest = "x-imagecloud-func-test"

	HeaderUserAgent = "User-Agent"

	HeaderXAll = [][]string{
		HeaderXTraceID,
		HeaderXTimeZone,
		HeaderXUDID,
		HeaderXSysVersion,
		HeaderXAppPkg,
		HeaderXAppVersion,
		HeaderXDeviceModel,
		HeaderXDeviceType,
		HeaderXIssueCountry,
		HeaderXDisplayVersion,
		HeaderXSecurityExpire,
		HeaderXSecuritySign,
	}
)
