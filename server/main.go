package main

import (
	"context"
	"os"

	"github.com/gogu-x/platform/conf"
	"github.com/gogu-x/platform/httpapi"
	"github.com/gogu-x/platform/project"
	"github.com/gogu-x/tree"
	"github.com/gogu-x/tree/db/mongorpc"
	"github.com/gogu-x/tree/tlog"
	"github.com/urfave/cli/v3"
)

func main() {
	defer tlog.Shutdown(tlog.DefaultFlushTimeout)
	cmd := &cli.Command{
		Name:  "platform",
		Usage: "standalone multi-project isolated HTTP platform server",
		Flags: conf.Flags(),
		Action: func(_ context.Context, c *cli.Command) error {
			conf.Apply(c)
			tlog.NewLog(conf.LogPath, 0)

			db := mongorpc.Connect(
				conf.MongoURL,
				conf.MongoUsername,
				conf.MongoPassword,
				"platform_directory",
			)
			client := db.Client()

			tree.Spawn(
				project.NewRegistryActor(project.MongoRepoFactory(client)),
				httpapi.NewActor(conf.Addr, httpapi.NewMongoDirectoryStore(client)),
			)

			tree.Start()
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		tlog.Fatal("[platform/main] 服务退出, err=%v", err)
	}
}
