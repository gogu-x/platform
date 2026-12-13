package def

const (
	// PF 平台 HTTP 服务 Actor 名称。
	PF = "PF"

	// PlatformRegistry 平台多项目隔离 Actor 注册中心名称。
	PlatformRegistry = "PF_REGISTRY"
)

// PlatformProjectActorName 返回单个项目的隔离 Actor 注册名。
func PlatformProjectActorName(projectID string) string { return "PF_PROJECT_" + projectID }
