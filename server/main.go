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
		Action: func(ctx context.Context, c *cli.Command) error {
			conf.Apply(c)
			tlog.NewLog(conf.LogPath, 0)

			db := mongorpc.Connect(
				conf.MongoURL,
				conf.MongoUsername,
				conf.MongoPassword,
				"platform_directory",
			)
			client := db.Client()

			api := httpapi.NewActor(conf.Addr, httpapi.NewMongoDirectoryStore(client))
			if err := api.ConnectIdentity(ctx, client); err != nil {
				return err
			}
			tree.Spawn(
				project.NewRegistryActor(project.MongoRepoFactory(client)),
				api,
			)

			tree.Start()
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		tlog.Fatal("[platform/main] 服务退出, err=%v", err)
	}
}
