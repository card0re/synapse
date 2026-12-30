package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/card0re/synapse/internal/domain"
)

type ledgerSpy struct {
	domain.UserRepository

	deal  domain.Deal
	skill domain.Skill

	minutesCalls  int
	transferCalls int
	created       int
	completed     int
	lastStatus    string
	skillErr      error
	expired       []domain.Deal
}

var telegramIDs = map[string]int64{"learner": 1, "master": 2}

func (s *ledgerSpy) GetUserTelegramID(_ context.Context, id string) (*int64, error) {
	tg := telegramIDs[id]
	return &tg, nil
}
func (s *ledgerSpy) CleanStaleDeals(context.Context) error { return nil }
func (s *ledgerSpy) GetExpiredDeals(context.Context) ([]domain.Deal, error) {
	return s.expired, nil
}
func (s *ledgerSpy) ClaimUpcomingDeals(context.Context) ([]domain.Deal, error) {
	return s.expired, nil
}

type sent struct {
	to   int64
	text string
}

type inbox chan sent

func (i inbox) SendNotification(to int64, text string) error {
	i <- sent{to, text}
	return nil
}

func (i inbox) next(t *testing.T) sent {
	t.Helper()
	select {
	case m := <-i:
		return m
	case <-time.After(2 * time.Second):
		t.Fatal("сповіщення не прийшло")
		return sent{}
	}
}

func (s *ledgerSpy) GetSkillByID(context.Context, string) (*domain.Skill, error) {
	return &s.skill, s.skillErr
}
func (s *ledgerSpy) GetDealByID(context.Context, string) (*domain.Deal, error) {
	return &s.deal, nil
}
func (s *ledgerSpy) GetUserByID(context.Context, string) (*domain.User, error) {
	return &domain.User{ID: "learner", BalanceMinutes: 120}, nil
}
func (s *ledgerSpy) CreateDeal(context.Context, string, string) error { s.created++; return nil }
func (s *ledgerSpy) CompleteDeal(context.Context, string) error       { s.completed++; return nil }
func (s *ledgerSpy) UpdateUserMinutes(context.Context, string, int, int) error {
	s.minutesCalls++
	return nil
}
func (s *ledgerSpy) TransferFrozenToMaster(context.Context, string, string, int) error {
	s.transferCalls++
	return nil
}
func (s *ledgerSpy) UpdateDealStatus(_ context.Context, _ string, status string, _ *time.Time) error {
	s.lastStatus = status
	return nil
}

func newSpy(dealStatus string) (*ledgerSpy, domain.UserUseCase) {
	spy := &ledgerSpy{
		deal:  domain.Deal{ID: "d-1", SkillID: "s-1", InitiatorID: "learner", ReceiverID: "master", StudentID: "learner", TeacherID: "master", Status: dealStatus},
		skill: domain.Skill{ID: "s-1", UserID: "master", Title: "Go", Price: 60},
	}
	return spy, NewUserUseCase(spy, nil, nil)
}

func TestCreateDealChargesOnce(t *testing.T) {
	spy, uc := newSpy("pending")
	if err := uc.CreateDeal(context.Background(), "s-1", "learner"); err != nil {
		t.Fatal(err)
	}
	if spy.created != 1 {
		t.Errorf("repo.CreateDeal викликано %d разів, очікувалось 1", spy.created)
	}
	if spy.minutesCalls != 0 {
		t.Errorf("юзкейс списав хвилини сам (%d викликів) — разом із транзакцією це подвійна ціна", spy.minutesCalls)
	}
}

func TestStatusChangesDoNotMoveMinutes(t *testing.T) {
	for _, status := range []string{"rejected", "cancelled", "completed"} {
		t.Run(status, func(t *testing.T) {
			spy, uc := newSpy("pending")
			if err := uc.UpdateDealStatus(context.Background(), "d-1", status, nil); err != nil {
				t.Fatal(err)
			}
			if spy.minutesCalls != 0 || spy.transferCalls != 0 {
				t.Errorf("юзкейс рухав хвилини повз транзакцію: minutes=%d transfer=%d", spy.minutesCalls, spy.transferCalls)
			}
		})
	}
}

func TestCompletedGoesThroughCompleteDeal(t *testing.T) {
	spy, uc := newSpy("accepted")
	if err := uc.UpdateDealStatus(context.Background(), "d-1", "completed", nil); err != nil {
		t.Fatal(err)
	}
	if spy.completed != 1 {
		t.Errorf("repo.CompleteDeal викликано %d разів, очікувалось 1", spy.completed)
	}
}

func TestCancelOfAcceptedBecomesRequest(t *testing.T) {
	spy, uc := newSpy("accepted")
	if err := uc.UpdateDealStatus(context.Background(), "d-1", "cancelled", nil); err != nil {
		t.Fatal(err)
	}
	if spy.lastStatus != "cancel_requested" {
		t.Errorf("статус угоди став %q, очікувався cancel_requested", spy.lastStatus)
	}
}

func TestTeacherHearsAboutCancelAndDispute(t *testing.T) {
	for _, status := range []string{"cancelled", "disputed"} {
		t.Run(status, func(t *testing.T) {
			_, uc := newSpy("accepted")
			box := make(inbox, 4)
			uc.SetNotifier(box)
			if err := uc.UpdateDealStatus(context.Background(), "d-1", status, nil); err != nil {
				t.Fatal(err)
			}
			if m := box.next(t); m.to != telegramIDs["master"] {
				t.Errorf("сповіщення пішло до %d: %s", m.to, m.text)
			}
		})
	}
}

func TestLessonTimeIsKyivTime(t *testing.T) {
	_, uc := newSpy("pending")
	box := make(inbox, 4)
	uc.SetNotifier(box)
	at := time.Date(2026, 12, 30, 16, 0, 0, 0, time.UTC)
	if err := uc.UpdateDealStatus(context.Background(), "d-1", "accepted", &at); err != nil {
		t.Fatal(err)
	}
	if m := box.next(t); m.to != telegramIDs["learner"] || !strings.Contains(m.text, "18:00 30.12") {
		t.Errorf("не той час або адресат: %+v", m)
	}
}

func TestReminderUsesKyivTimeAndSurvivesDeletedListing(t *testing.T) {
	spy, uc := newSpy("accepted")
	spy.skillErr = errors.New("немає")
	at := time.Date(2026, 7, 1, 15, 0, 0, 0, time.UTC)
	spy.expired = []domain.Deal{{ID: "d-1", StudentID: "learner", TeacherID: "master", ScheduledAt: &at}}
	box := make(inbox, 4)
	uc.SetNotifier(box)
	if err := uc.CheckUpcomingLessons(context.Background()); err != nil {
		t.Fatal(err)
	}
	a, b := box.next(t), box.next(t)
	if a.to+b.to != 3 || !strings.Contains(a.text, "18:00") {
		t.Errorf("нагадування: %+v %+v", a, b)
	}
}

func TestDealMovesWithoutItsListing(t *testing.T) {
	spy, uc := newSpy("accepted")
	spy.skillErr = errors.New("немає")
	if err := uc.UpdateDealStatus(context.Background(), "d-1", "completed", nil); err != nil {
		t.Fatal(err)
	}
	if spy.completed != 1 {
		t.Error("угода без оголошення не завершилась")
	}
}

func TestExpiredDealsCloseThemselves(t *testing.T) {
	spy, uc := newSpy("accepted")
	spy.expired = []domain.Deal{{ID: "d-1", Status: "accepted"}}
	if err := uc.CleanStaleDeals(context.Background()); err != nil {
		t.Fatal(err)
	}
	if spy.completed != 1 {
		t.Error("урок без підтвердження не оплачено")
	}

	spy, uc = newSpy("cancel_requested")
	spy.expired = []domain.Deal{{ID: "d-1", Status: "cancel_requested"}}
	if err := uc.CleanStaleDeals(context.Background()); err != nil {
		t.Fatal(err)
	}
	if spy.lastStatus != "cancelled" {
		t.Errorf("запит без відповіді став %q", spy.lastStatus)
	}
}
