package db

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/pkg/types"
	"github.com/iautre/pixwharf/internal/store"
	"github.com/jackc/pgx/v5/pgtype"
)

// q 按当前驱动（PostgreSQL / SQLite）返回统一查询入口。
func q(ctx context.Context) *store.Queries {
	return store.From(ctx)
}

// --- pgtype.Text helpers ---

func pt(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: true}
}

func ts(t pgtype.Text) string {
	if t.Valid {
		return t.String
	}
	return ""
}

// --- pgtype.Int4 helpers ---

func pi(n int64) pgtype.Int4 {
	return pgtype.Int4{Int32: int32(n), Valid: true}
}

func piStatus(s types.Status) pgtype.Int4 {
	return pgtype.Int4{Int32: int32(s), Valid: true}
}

func ti(n pgtype.Int4) int64 {
	if n.Valid {
		return int64(n.Int32)
	}
	return 0
}

func tiStatus(n pgtype.Int4) types.Status {
	if n.Valid {
		return types.Status(n.Int32)
	}
	return 0
}

// --- pgtype.Bool helpers ---

func pb(b bool) pgtype.Bool {
	return pgtype.Bool{Bool: b, Valid: true}
}

func tb(b pgtype.Bool) bool {
	return b.Valid && b.Bool
}

// --- pgtype.Timestamptz helpers ---

func ptz(t *gowk.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.Time, Valid: true}
}

func ttz(t pgtype.Timestamptz) *gowk.Time {
	if !t.Valid {
		return nil
	}
	return &gowk.Time{Time: t.Time}
}
