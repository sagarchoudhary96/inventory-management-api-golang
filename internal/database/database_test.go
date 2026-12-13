package database

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestBuildDSN(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_PORT", "")

	defaultDSN := BuildDSN()
	assert.Contains(t, defaultDSN, "host=localhost")
	assert.Contains(t, defaultDSN, "user=postgres")
	assert.Contains(t, defaultDSN, "password=postgres")
	assert.Contains(t, defaultDSN, "dbname=inventory_management")
	assert.Contains(t, defaultDSN, "port=5432")

	t.Setenv("DATABASE_URL", "postgres://custom:secret@db:5432/customdb")
	assert.Equal(t, "postgres://custom:secret@db:5432/customdb", BuildDSN())
}

func newMockGormDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	dialector := postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	})
	db, err := gorm.Open(dialector, &gorm.Config{})
	require.NoError(t, err)
	return db, mock
}

func TestSeedDatabaseSkipsWhenNonEmpty(t *testing.T) {
	db, mock := newMockGormDB(t)

	mock.ExpectQuery(`SELECT count\(\*\) FROM "items"`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))

	err := SeedDatabase(db)
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSeedDatabaseInserts20ItemsWhenEmpty(t *testing.T) {
	db, mock := newMockGormDB(t)

	mock.ExpectQuery(`SELECT count\(\*\) FROM "items"`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "items"`).
		WillReturnResult(sqlmock.NewResult(0, 20))
	mock.ExpectCommit()

	err := SeedDatabase(db)
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
