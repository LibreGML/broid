package schema_guard

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/yougeban/ugb-server/migrations"
)

func TestRequireTablesAcceptsProductionLowercaseNames(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows := sqlmock.NewRows([]string{"TABLE_NAME"})
	for table := range legacyTables {
		rows.AddRow(table)
	}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE()")).WillReturnRows(rows)
	if err := requireTables(context.Background(), db, legacyTables); err != nil {
		t.Fatal(err)
	}
}

func TestMigrationStateCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name       string
		version    uint
		dirty      bool
		rows       int
		table      bool
		queryError bool
		wantOK     bool
	}{
		{"current", migrations.LatestVersion, false, 1, true, false, true},
		{"rollback-only", migrations.MinRuntimeVersion - 1, false, 1, true, false, false},
		{"old", migrations.MinRuntimeVersion - 2, false, 1, true, false, false},
		{"future", migrations.MaxRuntimeVersion + 1, false, 1, true, false, false},
		{"dirty", migrations.MinRuntimeVersion - 1, true, 1, true, false, false},
		{"missing-table", migrations.MinRuntimeVersion - 1, false, 0, false, false, false},
		{"empty", migrations.MinRuntimeVersion - 1, false, 0, true, false, false},
		{"multiple", migrations.MinRuntimeVersion - 1, false, 2, true, false, false},
		{"query-error", migrations.MinRuntimeVersion - 1, false, 1, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			tableCount := 0
			if tc.table {
				tableCount = 1
			}
			mock.ExpectQuery("SELECT COUNT").WithArgs(migrations.TableName).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(tableCount))
			if tc.table {
				q := mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM ugb_schema_migrations"))
				if tc.queryError {
					q.WillReturnError(errors.New("query failed"))
				} else {
					q.WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(tc.rows))
					if tc.rows == 1 {
						mock.ExpectQuery("SELECT version, dirty").WillReturnRows(sqlmock.NewRows([]string{"version", "dirty"}).AddRow(tc.version, tc.dirty))
					}
				}
			}
			err = assertMigrationState(context.Background(), db)
			if (err == nil) != tc.wantOK {
				t.Fatalf("error = %v, wantOK = %v", err, tc.wantOK)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRuntimeCompatibilityIncludesEmbeddedVersion(t *testing.T) {
	if migrations.LatestVersion < migrations.MinRuntimeVersion || migrations.LatestVersion > migrations.MaxRuntimeVersion {
		t.Fatal("embedded migration is outside runtime compatibility range")
	}
}
