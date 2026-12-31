package main

import (
	"log"
	"os"

	"go-sample-app-v1/di"

	"go.uber.org/fx"
)

// 部品の定義は、機能ごとに di パッケージのファイルにある。
// 引数がなければ Web サーバーを起動する。引数があれば、その名前のバッチを実行して終了する。
func main() {
	if len(os.Args) > 1 {
		if err := di.RunBatch(os.Args[1]); err != nil {
			log.Fatal(err)
		}
		return
	}
	fx.New(
		di.DB,
		di.Auth,
		di.User,
		di.Task,
		di.Server,
	).Run()
}
