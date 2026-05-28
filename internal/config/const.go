package config

var (
	HeaderXToken          = "x-imagecloud-token"
	HeaderXTraceID        = "x-imagecloud-trace-id"
	HeaderXTimeZone       = "x-imagecloud-time-zone"
	HeaderXUDID           = "x-imagecloud-udid"
	HeaderXSysVersion     = "x-imagecloud-sys-version"
	HeaderXAppPkg         = "x-imagecloud-app-pkg"
	HeaderXAppVersion     = "x-imagecloud-app-version"
	HeaderXDeviceModel    = "x-imagecloud-device-model"
	HeaderXDeviceType     = "x-imagecloud-device-type"
	HeaderXIssueCountry   = "x-imagecloud-issue-country"
	HeaderXDisplayVersion = "x-imagecloud-display-version"
	HeaderXSecurityExpire = "x-imagecloud-security-expire"
	HeaderXSecuritySign   = "x-imagecloud-security-signature"

	HeaderXMock     = "x-imagecloud-mock"
	HeaderXFuncTest = "x-imagecloud-func-test"

	HeaderUserAgent = "User-Agent"

	HeaderXAll = []string{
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
