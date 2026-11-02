// Read-only audit. Credentials remain in-process; never print DSNs or grants' principals.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	out := map[string]any{}
	env, err := godotenv.Read(".env")
	if err != nil {
		fail()
	}
	cfg, err := mysql.ParseDSN(env["UGB_MYSQL_DSN"])
	if err != nil {
		fail()
	}
	cfg.Net, cfg.Addr = "tcp", "127.0.0.1:23307"
	cfg.Timeout, cfg.ReadTimeout = 5*time.Second, 5*time.Second
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		fail()
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	rows, err := db.QueryContext(ctx, "SHOW GRANTS FOR CURRENT_USER")
	if err != nil {
		fail()
	}
	var grants []string
	for rows.Next() {
		var grant string
		if rows.Scan(&grant) != nil {
			fail()
		}
		parts := strings.SplitN(grant, " TO ", 2)
		grants = append(grants, parts[0])
	}
	if rows.Err() != nil {
		fail()
	}
	rows.Close()
	out["mysqlGrantsWithoutPrincipal"] = grants
	// This connection intentionally has no credentials and only PINGs loopback.
	r := redis.NewClient(&redis.Options{Addr: "127.0.0.1:26380", DialTimeout: 3 * time.Second, ReadTimeout: 3 * time.Second})
	defer r.Close()
	err = r.Ping(ctx).Err()
	if err == nil {
		out["redisUnauthenticatedPing"] = "accepted"
	} else if strings.Contains(err.Error(), "NOAUTH") {
		out["redisUnauthenticatedPing"] = "requires-authentication"
	} else {
		out["redisUnauthenticatedPing"] = "unavailable"
	}
	json.NewEncoder(os.Stdout).Encode(out)
}
func fail() { os.Stderr.WriteString("read-only permission audit unavailable\n"); os.Exit(1) }
