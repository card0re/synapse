package postgres

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/card0re/synapse/internal/domain"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

var ctx = context.Background()

func testRepo(t *testing.T) (*UserRepo, *sqlx.DB) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL не задано")
	}
	conn, err := pgconn.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := pgconn.ParseConfig(dsn)
	if !strings.HasSuffix(cfg.Database, "_test") {
		t.Fatalf("база %q не схожа на тестову", cfg.Database)
	}
	files, _ := filepath.Glob("../../../migrations/*.up.sql")
	sort.Strings(files)
	script := `DO $$ BEGIN CREATE ROLE cloudsqlsuperuser; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
		DROP SCHEMA public CASCADE; CREATE SCHEMA public;`
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		script += "\n" + string(b)
	}
	if _, err := conn.Exec(ctx, script).ReadAll(); err != nil {
		t.Fatal(err)
	}
	conn.Close(ctx)

	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	EnsureSchema(db)
	EnsureSchema(db)
	return NewUserRepository(db), db
}

func addUser(t *testing.T, db *sqlx.DB, name string) string {
	t.Helper()
	var id string
	err := db.Get(&id, `INSERT INTO users (username, email, email_verified, balance_minutes) VALUES ($1::text, $1::text || '@example.com', true, 120) RETURNING id`, name)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func addSkill(t *testing.T, db *sqlx.DB, owner, kind string) string {
	t.Helper()
	var id string
	if err := db.Get(&id, `INSERT INTO skills (user_id, type, title, price) VALUES ($1, $2, 'Go', 60) RETURNING id::text`, owner, kind); err != nil {
		t.Fatal(err)
	}
	return id
}

func openDeal(t *testing.T, r *UserRepo, db *sqlx.DB, skill, initiator string) string {
	t.Helper()
	if err := r.CreateDeal(ctx, skill, initiator); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := db.Get(&id, `SELECT id FROM deals WHERE initiator_id = $1 ORDER BY created_at DESC LIMIT 1`, initiator); err != nil {
		t.Fatal(err)
	}
	return id
}

func move(t *testing.T, r *UserRepo, deal, status string) {
	t.Helper()
	at := time.Now().Add(24 * time.Hour)
	if err := r.UpdateDealStatus(ctx, deal, status, &at); err != nil {
		t.Fatalf("%s: %v", status, err)
	}
}

func wantMinutes(t *testing.T, db *sqlx.DB, who, id string, balance, frozen int) {
	t.Helper()
	var got struct {
		Balance int `db:"balance_minutes"`
		Frozen  int `db:"frozen_minutes"`
	}
	if err := db.Get(&got, `SELECT balance_minutes, frozen_minutes FROM users WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if got.Balance != balance || got.Frozen != frozen {
		t.Errorf("%s: баланс %d, заморожено %d; очікувалось %d і %d", who, got.Balance, got.Frozen, balance, frozen)
	}
}

func TestTeachListingChargesTheApplicant(t *testing.T) {
	r, db := testRepo(t)
	teacher, student := addUser(t, db, "teacher"), addUser(t, db, "student")
	deal := openDeal(t, r, db, addSkill(t, db, teacher, "teach"), student)
	wantMinutes(t, db, "учень після заявки", student, 60, 60)
	move(t, r, deal, "accepted")
	wantMinutes(t, db, "учень після згоди", student, 60, 60)
	if err := r.CompleteDeal(ctx, deal); err != nil {
		t.Fatal(err)
	}
	wantMinutes(t, db, "учень", student, 60, 0)
	wantMinutes(t, db, "ментор", teacher, 180, 0)
}

func TestLearnListingChargesItsAuthorOnlyAfterConsent(t *testing.T) {
	r, db := testRepo(t)
	student, teacher := addUser(t, db, "student"), addUser(t, db, "teacher")
	skill := addSkill(t, db, student, "learn")

	declined := openDeal(t, r, db, skill, teacher)
	wantMinutes(t, db, "автор до згоди", student, 120, 0)
	wantMinutes(t, db, "ментор до згоди", teacher, 120, 0)
	move(t, r, declined, "rejected")
	wantMinutes(t, db, "автор після відмови", student, 120, 0)

	deal := openDeal(t, r, db, skill, teacher)
	move(t, r, deal, "accepted")
	wantMinutes(t, db, "автор після згоди", student, 60, 60)
	at := time.Now()
	if err := r.UpdateDealStatus(ctx, deal, "accepted", &at); err == nil {
		t.Error("повторна згода пройшла")
	}
	wantMinutes(t, db, "автор після повторної згоди", student, 60, 60)
	if err := r.CompleteDeal(ctx, deal); err != nil {
		t.Fatal(err)
	}
	wantMinutes(t, db, "автор", student, 60, 0)
	wantMinutes(t, db, "ментор", teacher, 180, 0)

	learning, err := r.GetOutgoingDeals(ctx, student)
	if err != nil || len(learning) != 2 || learning[0].MasterID != teacher || learning[0].InitiatedByMe {
		t.Errorf("навчання автора: %+v, %v", learning, err)
	}
}

func TestLearnListingRefundsAfterCancel(t *testing.T) {
	r, db := testRepo(t)
	student, teacher := addUser(t, db, "student"), addUser(t, db, "teacher")
	deal := openDeal(t, r, db, addSkill(t, db, student, "learn"), teacher)
	move(t, r, deal, "accepted")
	move(t, r, deal, "cancel_requested")
	move(t, r, deal, "cancelled")
	wantMinutes(t, db, "автор", student, 120, 0)
	wantMinutes(t, db, "ментор", teacher, 120, 0)
}

func TestLearnListingNeedsBalanceAtConsent(t *testing.T) {
	r, db := testRepo(t)
	student, teacher := addUser(t, db, "student"), addUser(t, db, "teacher")
	deal := openDeal(t, r, db, addSkill(t, db, student, "learn"), teacher)
	db.MustExec(`UPDATE users SET balance_minutes = 10 WHERE id = $1`, student)
	at := time.Now()
	err := r.UpdateDealStatus(ctx, deal, "accepted", &at)
	var rule domain.RuleError
	if !errors.As(err, &rule) {
		t.Fatalf("очікувалась зрозуміла відмова, отримано %v", err)
	}
	wantMinutes(t, db, "автор", student, 10, 0)
}

func TestDealOutlivesItsListing(t *testing.T) {
	r, db := testRepo(t)
	teacher, student := addUser(t, db, "teacher"), addUser(t, db, "student")
	skill := addSkill(t, db, teacher, "teach")
	deal := openDeal(t, r, db, skill, student)
	move(t, r, deal, "accepted")
	if err := r.DeleteSkill(ctx, skill); err != nil {
		t.Fatal(err)
	}
	out, err := r.GetOutgoingDeals(ctx, student)
	if err != nil || len(out) != 1 {
		t.Errorf("учень бачить %d угод, %v", len(out), err)
	}
	in, err := r.GetIncomingDeals(ctx, teacher)
	if err != nil || len(in) != 1 {
		t.Errorf("ментор бачить %d угод, %v", len(in), err)
	}
}

func TestDeclinedCancelKeepsTheLesson(t *testing.T) {
	r, db := testRepo(t)
	teacher, student := addUser(t, db, "teacher"), addUser(t, db, "student")
	deal := openDeal(t, r, db, addSkill(t, db, teacher, "teach"), student)
	move(t, r, deal, "accepted")
	var before, after struct {
		At  time.Time `db:"scheduled_at"`
		URL string    `db:"meeting_url"`
	}
	db.Get(&before, `SELECT scheduled_at, meeting_url FROM deals WHERE id = $1`, deal)
	move(t, r, deal, "cancel_requested")
	if err := r.UpdateDealStatus(ctx, deal, "accepted", nil); err != nil {
		t.Fatal(err)
	}
	db.Get(&after, `SELECT scheduled_at, meeting_url FROM deals WHERE id = $1`, deal)
	if before != after || before.URL == "" {
		t.Errorf("урок змінився: %v -> %v", before, after)
	}
	wantMinutes(t, db, "учень", student, 60, 60)
}

func TestOnlyOverdueDealsExpire(t *testing.T) {
	r, db := testRepo(t)
	teacher, student := addUser(t, db, "teacher"), addUser(t, db, "student")
	deal := openDeal(t, r, db, addSkill(t, db, teacher, "teach"), student)
	move(t, r, deal, "accepted")

	due, err := r.GetExpiredDeals(ctx)
	if err != nil || len(due) != 0 {
		t.Fatalf("майбутній урок уже прострочений: %v %v", due, err)
	}
	past := time.Now().Add(-50 * time.Hour)
	db.MustExec(`UPDATE deals SET status = 'pending' WHERE id = $1`, deal)
	if err := r.UpdateDealStatus(ctx, deal, "accepted", &past); err != nil {
		t.Fatal(err)
	}
	if due, _ = r.GetExpiredDeals(ctx); len(due) != 1 || due[0].StudentID != student || due[0].TeacherID != teacher {
		t.Errorf("урок двохдобової давнини не прострочений: %+v", due)
	}
	move(t, r, deal, "disputed")
	if due, _ = r.GetExpiredDeals(ctx); len(due) != 0 {
		t.Error("спір закрився б сам")
	}
	db.MustExec(`UPDATE deals SET status = 'accepted', auto_close_at = NULL WHERE id = $1`, deal)
	if due, _ = r.GetExpiredDeals(ctx); len(due) != 0 {
		t.Error("угода без строку закрилась би сама")
	}
}

func TestLessonIsRemindedOnce(t *testing.T) {
	r, db := testRepo(t)
	teacher, student := addUser(t, db, "teacher"), addUser(t, db, "student")
	deal := openDeal(t, r, db, addSkill(t, db, teacher, "teach"), student)
	kyiv := time.FixedZone("EET", 2*60*60)
	at := time.Now().In(kyiv).Add(time.Hour)
	if err := r.UpdateDealStatus(ctx, deal, "accepted", &at); err != nil {
		t.Fatal(err)
	}
	first, err := r.ClaimUpcomingDeals(ctx)
	if err != nil || len(first) != 1 {
		t.Fatalf("перше нагадування: %d, %v", len(first), err)
	}
	if got := first[0].ScheduledAt.Unix(); got != at.Unix() {
		t.Errorf("час уроку поїхав на %d с", got-at.Unix())
	}
	if second, _ := r.ClaimUpcomingDeals(ctx); len(second) != 0 {
		t.Error("нагадування прийшло вдруге")
	}
}

func say(t *testing.T, r *UserRepo, from, to, text string, reply *int64) *domain.Message {
	t.Helper()
	m := &domain.Message{SenderID: from, ReceiverID: to, Text: text, ReplyToID: reply}
	if err := r.SaveMessage(ctx, m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestChatPersistsRepliesEditsAndReactions(t *testing.T) {
	r, db := testRepo(t)
	anna, bob := addUser(t, db, "anna"), addUser(t, db, "bob")
	m := say(t, r, anna, bob, "привіт", nil)
	if m.ID == 0 || m.CreatedAt.IsZero() {
		t.Fatalf("повідомлення без справжнього id: %+v", m)
	}
	id := int64(m.ID)
	say(t, r, bob, anna, "відповідь", &id)

	if ok, _ := r.EditMessage(ctx, m.ID, bob, anna, "підміна"); ok {
		t.Error("чуже повідомлення вдалося змінити")
	}
	if ok, err := r.EditMessage(ctx, m.ID, anna, bob, "привіт!"); !ok || err != nil {
		t.Errorf("своє повідомлення не змінилось: %v", err)
	}
	if ok, err := r.ReactToMessage(ctx, m.ID, bob, anna, "👍"); !ok || err != nil {
		t.Errorf("реакція не збереглась: %v", err)
	}
	if ok, _ := r.ReactToMessage(ctx, m.ID, addUser(t, db, "eve"), anna, "👎"); ok {
		t.Error("стороння людина поставила реакцію")
	}
	h, err := r.GetChatHistory(ctx, anna, bob)
	if err != nil || len(h) != 2 {
		t.Fatalf("історія: %d, %v", len(h), err)
	}
	if h[0].Text != "привіт!" || !h[0].IsEdited || h[0].Reaction != "👍" || h[1].ReplyToID == nil || *h[1].ReplyToID != id {
		t.Errorf("після перезавантаження загубилось: %+v", h)
	}
}

func TestDeletedChatStaysWithThePartner(t *testing.T) {
	r, db := testRepo(t)
	anna, bob := addUser(t, db, "anna"), addUser(t, db, "bob")
	say(t, r, bob, anna, "погроза", nil)
	if err := r.DeleteChatHistory(ctx, bob, anna); err != nil {
		t.Fatal(err)
	}
	if h, _ := r.GetChatHistory(ctx, bob, anna); len(h) != 0 {
		t.Error("у того, хто видалив, чат лишився")
	}
	if c, _ := r.GetUserChats(ctx, bob); len(c) != 0 {
		t.Error("видалений чат лишився у списку")
	}
	if h, _ := r.GetChatHistory(ctx, anna, bob); len(h) != 1 {
		t.Error("у співрозмовника історія зникла")
	}
	if c, _ := r.GetUserChats(ctx, anna); len(c) != 1 || c[0].UnreadCount != 1 {
		t.Errorf("список співрозмовника: %+v", c)
	}
	say(t, r, anna, bob, "нове", nil)
	if h, _ := r.GetChatHistory(ctx, bob, anna); len(h) != 1 || h[0].Text != "нове" {
		t.Errorf("нове повідомлення після видалення: %+v", h)
	}
}

func TestGoogleClaimEvictsPreRegisteredPassword(t *testing.T) {
	r, db := testRepo(t)
	u, err := r.CreateUserWithEmail(ctx, "victim@example.com", "$2a$attacker", "victim")
	if err != nil {
		t.Fatal(err)
	}
	db.MustExec(`UPDATE users SET telegram_id = 666, telegram_link_token = 'x' WHERE id = $1`, u.ID)
	now := time.Now()
	if err := r.ClaimByVerifiedEmail(ctx, u.ID, now); err != nil {
		t.Fatal(err)
	}
	got, _ := r.GetUserByID(ctx, u.ID)
	if (got.PasswordHash != nil && *got.PasswordHash != "") || got.TelegramID != nil || got.TelegramLinkToken != nil || !got.EmailVerified {
		t.Errorf("чужий вхід лишився: %+v", got)
	}
	if revoked, err := r.SessionRevoked(ctx, u.ID, now.Add(-time.Minute)); !revoked || err != nil {
		t.Errorf("старий токен діє: %v", err)
	}
	if revoked, _ := r.SessionRevoked(ctx, u.ID, now.Truncate(time.Second)); revoked {
		t.Error("свіжий токен власника відкликано")
	}
}

func TestGoogleClaimKeepsVerifiedAccount(t *testing.T) {
	r, db := testRepo(t)
	id := addUser(t, db, "owner")
	db.MustExec(`UPDATE users SET password_hash = '$2a$own', telegram_id = 5 WHERE id = $1`, id)
	if err := r.ClaimByVerifiedEmail(ctx, id, time.Now()); err != nil {
		t.Fatal(err)
	}
	got, _ := r.GetUserByID(ctx, id)
	if got.PasswordHash == nil || got.TelegramID == nil {
		t.Error("підтверджений акаунт втратив свої способи входу")
	}
	if revoked, _ := r.SessionRevoked(ctx, id, time.Now().Add(-time.Hour)); revoked {
		t.Error("сесію підтвердженого акаунта відкликано")
	}
}

func TestReadQueriesRun(t *testing.T) {
	r, db := testRepo(t)
	teacher, student := addUser(t, db, "teacher"), addUser(t, db, "student")
	deal := openDeal(t, r, db, addSkill(t, db, student, "learn"), teacher)
	move(t, r, deal, "accepted")
	if err := r.CompleteDeal(ctx, deal); err != nil {
		t.Fatal(err)
	}
	if err := r.CreateReview(ctx, deal, student, teacher, 5, nil); err != nil {
		t.Fatal(err)
	}
	if feed, err := r.GetAllFeed(ctx, "", "", "", "", "", ""); err != nil || len(feed) != 1 {
		t.Errorf("стрічка: %d, %v", len(feed), err)
	}
	if top, err := r.GetLeaderboard(ctx); err != nil || len(top) != 1 || top[0].CompletedDeals != 1 {
		t.Errorf("топ: %+v, %v", top, err)
	}
	if a, err := r.GetUserAchievements(ctx, teacher); err != nil || a[1].CurrentProgress != 1 {
		t.Errorf("досягнення ментора: %+v, %v", a, err)
	}
	if a, _ := r.GetUserAchievements(ctx, student); a[1].CurrentProgress != 0 {
		t.Error("учню зараховано проведений урок")
	}
	if all, err := r.GetAllDealsAdmin(ctx); err != nil || len(all) != 1 || all[0].MasterName != "teacher" {
		t.Errorf("адмінка: %+v, %v", all, err)
	}
	if _, err := r.GetDealByID(ctx, deal); err != nil {
		t.Error(err)
	}
	if err := r.CleanStaleDeals(ctx); err != nil {
		t.Error(err)
	}
}
