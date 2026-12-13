package conf

import "github.com/urfave/cli/v3"

var (
	// Addr 平台服 HTTP 监听地址。
	Addr = ":7000"

	// MongoURL MongoDB 连接地址。
	MongoURL = "mongodb://127.0.0.1:27017"

	// MongoUsername MongoDB 认证用户名。
	MongoUsername = ""

	// MongoPassword MongoDB 认证密码。
	MongoPassword = ""

	// JWTSecret 平台集群共享的项目路由 Token 签名密钥。
	JWTSecret = "changeme-secret"

	// AdminUsername 和 AdminPassword 仅用于首次创建项目中心管理员。
	AdminUsername = "admin"
	AdminPassword string

	// LogPath 日志目录。
	LogPath = ""
)

func Flags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{Name: "admin-username", Value: AdminUsername, Usage: "initial project center administrator"},
		&cli.StringFlag{Name: "admin-password", Sources: cli.EnvVars("CENTER_BOOTSTRAP_PASSWORD"), Usage: "initial project center password (12-72 bytes)"},
		&cli.StringFlag{Name: "addr", Aliases: []string{"platform-addr"}, Value: Addr, Usage: "platform HTTP listen address"},
		&cli.StringFlag{Name: "mongo-url", Value: MongoURL, Usage: "MongoDB connection URI"},
		&cli.StringFlag{Name: "mongo-username", Usage: "MongoDB authentication username"},
		&cli.StringFlag{Name: "mongo-password", Usage: "MongoDB authentication password"},
		&cli.StringFlag{Name: "jwt-secret", Value: JWTSecret, Usage: "platform JWT signing secret"},
		&cli.StringFlag{Name: "log-path", Aliases: []string{"log_path"}, Usage: "log directory path"},
	}
}

func Apply(c *cli.Command) {
	AdminUsername = c.String("admin-username")
	AdminPassword = c.String("admin-password")
	if c.IsSet("addr") {
		Addr = c.String("addr")
	}
	if c.IsSet("mongo-url") {
		MongoURL = c.String("mongo-url")
	}
	if c.IsSet("mongo-username") {
		MongoUsername = c.String("mongo-username")
	}
	if c.IsSet("mongo-password") {
		MongoPassword = c.String("mongo-password")
	}
	if c.IsSet("jwt-secret") {
		JWTSecret = c.String("jwt-secret")
	}
	if c.IsSet("log-path") {
		LogPath = c.String("log-path")
	}
}
