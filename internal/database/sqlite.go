package database

import (
	"database/sql"
	"kubecheck/internal/guard"
	_ "modernc.org/sqlite"
)

func Refresh(rows [][]string) {
	db, e := sql.Open("sqlite", "reports/benchmark.db")
	guard.Check(e)
	defer db.Close()
	tx, e := db.Begin()
	guard.Check(e)
	defer tx.Rollback()
	_, e = tx.Exec("CREATE TABLE IF NOT EXISTS runs(provider TEXT,case_id TEXT,status TEXT,base TEXT,head TEXT,pr TEXT,started TEXT,ended TEXT,settings TEXT,raw TEXT,grade TEXT,reason TEXT,evidence TEXT, PRIMARY KEY(provider,case_id)); DELETE FROM runs")
	guard.Check(e)
	for _, r := range rows[1:] {
		args := []any{}
		for _, v := range r {
			args = append(args, v)
		}
		_, e = tx.Exec("INSERT INTO runs VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)", args...)
		guard.Check(e)
	}
	guard.Check(tx.Commit())
}
