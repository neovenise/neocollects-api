package collection

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/neovenise/neocollects-api/internal/platform/database"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	if url := database.TestURL(); url != "" {
		if err := database.Migrate(url, "../../migrations"); err != nil {
			println("migrations failed:", err.Error())
			os.Exit(1)
		}
		pool, err := database.NewPool(context.Background(), url)
		if err != nil {
			println("database unreachable:", err.Error())
			os.Exit(1)
		}
		testPool = pool
	}
	code := m.Run()
	if testPool != nil {
		testPool.Close()
	}
	os.Exit(code)
}

// Cards of the seed: a set id and a card id.
type cardKey struct{ set, id string }

var (
	alpha, beta, gamma = cardKey{"zzfr/one", "1"}, cardKey{"zzfr/one", "2"}, cardKey{"zzfr/one", "3"}
	delta, kanji       = cardKey{"zzfr/two", "1"}, cardKey{"zzjp/one", "1"}
)

func newTx(t *testing.T) pgx.Tx {
	t.Helper()
	if testPool == nil {
		t.Skip("no test database: set DATABASE_URL")
	}
	tx, err := testPool.Begin(context.Background())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	mustExec(t, tx, seed)
	return tx
}

func mustExec(t *testing.T, tx pgx.Tx, sql string, args ...any) {
	t.Helper()
	if _, err := tx.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// Two catalogs, one per region; alpha has a second variant.
const seed = `
INSERT INTO catalogs (id, region_code, language, position) VALUES ('zzfr', 'intl', 'fr', 1), ('zzjp', 'asia', 'ja', 2);
INSERT INTO languages (code, region_code, catalog_id, label, position) VALUES
  ('fr', 'intl', 'zzfr', 'French', 1), ('en', 'intl', 'zzen', 'English', 2),
  ('ja', 'asia', 'zzjp', 'Japanese', 3), ('zh-Hant', 'asia', 'zztw', 'Traditional Chinese', 4);
INSERT INTO sets (id, catalog_id, position, name, english_name, type, language, card_count, raw) VALUES
  ('zzfr/one', 'zzfr', 1, 'Un', 'One', 'expansion', 'fr', 3, '{}'),
  ('zzfr/two', 'zzfr', 2, 'Deux', 'Two', 'expansion', 'fr', 1, '{}'),
  ('zzjp/one', 'zzjp', 1, 'Ichi', 'One', 'expansion', 'ja', 1, '{}');
INSERT INTO cards (set_id, id, position, name, english_name, name_search, number_short, language, released_sort, default_variant, raw) VALUES
  ('zzfr/one', '1', 1, 'Alpha', 'Alpha', 'alpha', '1', 'fr', '', 'normal', '{}'),
  ('zzfr/one', '2', 2, 'Beta', 'Beta', 'beta', '2', 'fr', '', 'normal', '{}'),
  ('zzfr/one', '3', 3, 'Gamma', 'Gamma', 'gamma', '3', 'fr', '', 'normal', '{}'),
  ('zzfr/two', '1', 1, 'Delta', 'Delta', 'delta', '1', 'fr', '', 'normal', '{}'),
  ('zzjp/one', '1', 1, 'Kanji', 'Kanji', 'kanji', '1', 'ja', '', 'normal', '{}');
INSERT INTO variants (set_id, card_id, id, position, name, role, raw) VALUES
  ('zzfr/one', '1', 'normal', 1, 'Normal', 'standard', '{}'), ('zzfr/one', '1', 'reverse', 2, 'Reverse', 'parallel', '{}'),
  ('zzfr/one', '2', 'normal', 1, 'Normal', 'standard', '{}'), ('zzfr/one', '3', 'normal', 1, 'Normal', 'standard', '{}'),
  ('zzfr/two', '1', 'normal', 1, 'Normal', 'standard', '{}'), ('zzjp/one', '1', 'normal', 1, 'Normal', 'standard', '{}');
`

func newUser(t *testing.T, tx pgx.Tx, name string) string {
	t.Helper()
	var id string
	if err := tx.QueryRow(context.Background(),
		`INSERT INTO users (username, password_hash) VALUES ($1, 'x') RETURNING id::text`, name).Scan(&id); err != nil {
		t.Fatalf("new user: %v", err)
	}
	return id
}

func newRepo(t *testing.T) (*Repository, pgx.Tx) {
	t.Helper()
	tx := newTx(t)
	return NewRepository(tx), tx
}

func ctx() context.Context { return context.Background() }

func entry(card cardKey, condition, language string, quantity int) NewEntry {
	return NewEntry{SetID: card.set, CardID: card.id, Condition: condition, Language: language, Quantity: quantity}
}

func mustAdd(t *testing.T, r *Repository, user string, in NewEntry) AddResult {
	t.Helper()
	res, err := r.Add(ctx(), user, in, nil)
	if err != nil {
		t.Fatalf("add %+v: %v", in, err)
	}
	return res
}

func TestDeletingAnAccountRemovesItsCollectionAndKeys(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	if _, err := r.Add(ctx(), user, entry(alpha, "mint", "fr", 1), &Idempotency{Key: "k", RequestHash: []byte("h")}); err != nil {
		t.Fatal(err)
	}

	mustExec(t, tx, `DELETE FROM users WHERE id = $1`, user)

	var entries, keys int
	_ = tx.QueryRow(ctx(), `SELECT (SELECT count(*) FROM collection_entries WHERE user_id = $1), (SELECT count(*) FROM idempotency_keys WHERE user_id = $1)`, user).Scan(&entries, &keys)
	if entries != 0 || keys != 0 {
		t.Errorf("left %d entries and %d keys after the account was deleted", entries, keys)
	}
}
