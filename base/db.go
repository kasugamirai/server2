package base

import (
	"database/sql"
	"fmt"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	// db driver provider. 通过 db/sql标准接口使用 pgx库时必须导入此依赖
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/rs/zerolog/log"
)

func OpenEntClientWithPGX(databaseURL string) (*entsql.Driver, *sql.DB) {

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("Open sql failed.")
	}
	log.Info().Str("db", databaseURL).Msg("Open db.")

	var version string
	var searchPath string

	if err := db.QueryRow("select version()").Scan(&version); err != nil {
		log.Fatal().Err(err).Msg("Query psql version failed.")
	}
	if err := db.QueryRow(`SHOW search_path`).Scan(&searchPath); err != nil {
		log.Fatal().Err(err).Msg("Query search path failed.")
	}

	log.Info().
		Str("version", version).
		Str("search path", searchPath).
		Msg("Database info.")

	_, err = db.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", searchPath))
	if err != nil {
		log.Fatal().Err(err).Msg("Check schema failed.")
	}

	entDriver := entsql.OpenDB(dialect.Postgres, db)
	return entDriver, db
}
