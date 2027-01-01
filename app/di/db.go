// Package di は fx で組み立てる部品を、機能ごとのファイルに分けて定義する。
// 機能を足すときはファイルを 1 つ作り、main.go に 1 行足す。
package di

import (
	"os"
	"time"

	"go-sample-app-v1/config"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"go.uber.org/fx"
)

// DB はどの機能からも使う DB の接続。
var DB = fx.Module("db", fx.Provide(newDB))

func newDB(lc fx.Lifecycle) (*sqlx.DB, error) {
	dsn, err := config.DatabaseURL(os.Getenv)
	if err != nil {
		return nil, err
	}
	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		return nil, err
	}
	// 小さい RDS インスタンスでも接続があふれないようにし、古い接続は作り直す。
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	lc.Append(fx.StopHook(db.Close))
	return db, nil
}
