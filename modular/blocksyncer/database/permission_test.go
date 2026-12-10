package database

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/forbole/juno/v4/common"
	junodb "github.com/forbole/juno/v4/database"
	junomysql "github.com/forbole/juno/v4/database/mysql"
	"github.com/forbole/juno/v4/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestReplacePolicyStatementsToSQL(t *testing.T) {
	conn, _, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	gdb, err := gorm.Open(mysql.New(mysql.Config{Conn: conn, SkipInitializeWithVersion: true}),
		&gorm.Config{DisableAutomaticPing: true, SkipDefaultTransaction: true})
	require.NoError(t, err)
	db := &DB{Database: &junomysql.Database{Impl: junodb.Impl{Db: gdb}}}
	ctx := context.Background()
	policyID := common.BytesToHash([]byte{42})

	t.Run("empty replacement revokes existing statements", func(t *testing.T) {
		sql, args := db.ReplacePolicyStatementsToSQL(ctx, policyID, nil)
		require.Equal(t, "UPDATE `statements` SET `removed`=? WHERE policy_id = ? AND removed = ?", sql)
		require.Equal(t, []interface{}{true, policyID, false}, args)
	})
	t.Run("remove and insert have a fixed order and the same policy ID", func(t *testing.T) {
		sql, args := db.ReplacePolicyStatementsToSQL(ctx, policyID, []*models.Statements{
			{PolicyID: policyID, Effect: "EFFECT_ALLOW", ActionValue: 1},
		})
		update, insert, ok := strings.Cut(sql, "; ")
		require.True(t, ok)
		require.Contains(t, update, "UPDATE `statements`")
		require.True(t, strings.HasPrefix(insert, "INSERT INTO `statements`"))
		require.Equal(t, []interface{}{true, policyID, false, policyID}, args[:4])
	})
}
