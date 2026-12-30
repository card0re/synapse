package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type FeedItem struct {
	SkillID     string  `json:"skill_id" db:"skill_id"`
	Title       string  `json:"title" db:"title"`
	Description *string `json:"description" db:"description"`
	Type        string  `json:"type" db:"type"`
	Price       int     `json:"price" db:"price"`
	UserID      string  `json:"user_id" db:"user_id"`
	UserName    string  `json:"user_name" db:"user_name"`
	UserAvatar  string  `json:"user_avatar" db:"user_avatar"`
	CityName    string  `json:"city_name" db:"city_name"`
	UserRating  float64 `json:"user_rating" db:"user_rating"`
	BirthDate   *string `json:"-" db:"birth_date"`
}

func (f FeedItem) MarshalJSON() ([]byte, error) {
	type feedItem FeedItem
	return json.Marshal(struct {
		feedItem
		Age *int `json:"age"`
	}{feedItem(f), f.Age()})
}

func (f FeedItem) Age() *int {
	if f.BirthDate == nil || *f.BirthDate == "" {
		return nil
	}
	born, err := time.Parse(time.DateOnly, (*f.BirthDate)[:min(len(*f.BirthDate), 10)])
	if err != nil {
		return nil
	}

	now := time.Now()
	age := now.Year() - born.Year()
	if now.Month() < born.Month() || (now.Month() == born.Month() && now.Day() < born.Day()) {
		age--
	}
	if age <= 0 || age >= 120 {
		return nil
	}
	return &age
}

type City struct {
	ID   int    `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

type Skill struct {
	ID          string  `db:"id" json:"id"`
	UserID      string  `db:"user_id" json:"user_id"`
	Type        string  `db:"type" json:"type"`
	Title       string  `db:"title" json:"title"`
	Description *string `db:"description" json:"description"`
	CreatedAt   string  `db:"created_at" json:"created_at"`
	Price       int     `db:"price" json:"price"`
	IsActive    bool    `json:"is_active" db:"is_active"`

	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type Order struct {
	ID          uuid.UUID `json:"id" db:"id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	SkillID     int       `json:"skill_id" db:"skill_id"`
	OrderType   string    `json:"order_type" db:"order_type"`
	Description string    `json:"description" db:"description"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Deal struct {
	ID          string     `db:"id" json:"id"`
	SkillID     string     `db:"skill_id" json:"skill_id"`
	InitiatorID string     `db:"initiator_id" json:"initiator_id"`
	ReceiverID  string     `db:"receiver_id" json:"receiver_id"`
	StudentID   string     `db:"student_id" json:"student_id"`
	TeacherID   string     `db:"teacher_id" json:"teacher_id"`
	Status      string     `db:"status" json:"status"`
	CreatedAt   string     `db:"created_at" json:"created_at"`
	ScheduledAt *time.Time `db:"scheduled_at" json:"scheduled_at"`
	MeetingURL  string     `db:"meeting_url" json:"meeting_url"`
}

type Transaction struct {
	ID            uuid.UUID `json:"id" db:"id"`
	DealID        uuid.UUID `json:"deal_id" db:"deal_id"`
	SenderID      uuid.UUID `json:"sender_id" db:"sender_id"`
	ReceiverID    uuid.UUID `json:"receiver_id" db:"receiver_id"`
	AmountMinutes int       `json:"amount_minutes" db:"amount_minutes"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type IncomingDeal struct {
	DealID        string     `db:"deal_id" json:"deal_id"`
	SkillTitle    string     `db:"skill_title" json:"skill_title"`
	Price         int        `db:"price" json:"price"`
	InitiatedByMe bool       `db:"initiated_by_me" json:"initiated_by_me"`
	StudentName   *string    `db:"student_name" json:"student_name"`
	StudentPhone  *string    `db:"student_phone" json:"student_phone"`
	Status        string     `db:"status" json:"status"`
	ScheduledAt   *time.Time `db:"scheduled_at" json:"scheduled_at"`
	MeetingURL    *string    `db:"meeting_url" json:"meeting_url"`
}

type OutgoingDeal struct {
	DealID        string     `db:"deal_id" json:"deal_id"`
	SkillTitle    string     `db:"skill_title" json:"skill_title"`
	Price         int        `db:"price" json:"price"`
	InitiatedByMe bool       `db:"initiated_by_me" json:"initiated_by_me"`
	MasterName    *string    `db:"master_name" json:"master_name"`
	MasterPhone   *string    `db:"master_phone" json:"master_phone"`
	MasterID      string     `db:"master_id" json:"master_id"`
	Status        string     `db:"status" json:"status"`
	ScheduledAt   *time.Time `db:"scheduled_at" json:"scheduled_at"`
	MeetingURL    *string    `db:"meeting_url" json:"meeting_url"`
}

type User struct {
	ID            string  `db:"id" json:"id"`
	TelegramID    *int64  `db:"telegram_id" json:"telegram_id"`
	Username      string  `db:"username" json:"username"`
	FullName      *string `db:"full_name" json:"full_name"`
	PhoneNumber   *string `db:"phone_number" json:"phone_number"`
	Email         *string `db:"email" json:"email"`
	EmailVerified bool    `db:"email_verified" json:"email_verified"`
	BirthDate     *string `db:"birth_date" json:"birth_date"`

	PasswordHash      *string    `db:"password_hash" json:"-"`
	AuthCode          *string    `db:"auth_code" json:"-"`
	AuthCodeExpiresAt *time.Time `db:"auth_code_expires_at" json:"-"`
	TelegramLinkToken *string    `db:"telegram_link_token" json:"-"`

	BalanceMinutes  int `db:"balance_minutes" json:"balance_minutes"`
	FrozenMinutes   int `db:"frozen_minutes" json:"frozen_minutes"`
	MentoredMinutes int `db:"mentored_minutes" json:"mentored_minutes"`
	LearnedMinutes  int `db:"learned_minutes" json:"learned_minutes"`

	Rating    float64   `db:"rating" json:"rating"`
	Role      string    `db:"role" json:"role"`
	Bio       *string   `db:"bio" json:"bio"`
	AvatarURL *string   `db:"avatar_url" json:"avatar_url"`
	IsBanned  bool      `db:"is_banned" json:"is_banned"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`

	CityID       *int `db:"city_id" json:"city_id"`
	BonusClaimed bool `json:"bonus_claimed" db:"bonus_claimed"`
}

func (u User) PublicView() User {
	u.TelegramID = nil
	u.PhoneNumber = nil
	u.Email = nil
	u.BirthDate = nil
	u.FullName = nil
	u.BalanceMinutes = 0
	u.FrozenMinutes = 0
	u.MentoredMinutes = 0
	u.LearnedMinutes = 0
	u.IsBanned = false
	u.Role = ""
	return u
}

type AdminDeal struct {
	ID            string `db:"deal_id" json:"id"`
	SkillTitle    string `db:"skill_title" json:"skill_title"`
	InitiatorName string `db:"initiator_name" json:"initiator_name"`
	MasterName    string `db:"master_name" json:"master_name"`
	Status        string `db:"status" json:"status"`
	Price         int    `db:"price" json:"price"`
}

type ReviewResponse struct {
	ID           string    `db:"id" json:"id"`
	DealID       string    `db:"deal_id" json:"deal_id"`
	ReviewerName string    `db:"reviewer_name" json:"reviewer_name"`
	Score        int       `db:"score" json:"score"`
	Comment      *string   `db:"comment" json:"comment"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type AdminSkill struct {
	ID       string `db:"id" json:"id"`
	Username string `db:"username" json:"username"`
	Title    string `db:"title" json:"title"`
	Type     string `db:"type" json:"type"`
	Price    int    `db:"price" json:"price"`
	IsActive bool   `db:"is_active" json:"is_active"`
}

type DealNotificationData struct {
	SkillTitle string `db:"title"`
	MasterTGID int64  `db:"telegram_id"`
}

type DealStatusNotificationData struct {
	SkillTitle    string `db:"title"`
	MasterTGID    int64  `db:"master_tg"`
	InitiatorTGID int64  `db:"initiator_tg"`
}

type News struct {
	ID        int       `db:"id" json:"id"`
	UserID    *string   `db:"user_id" json:"user_id"`
	Title     string    `db:"title" json:"title"`
	Content   string    `db:"content" json:"content"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Message struct {
	ID          int       `db:"id" json:"id"`
	DealID      string    `db:"deal_id" json:"deal_id"`
	SenderID    string    `db:"sender_id" json:"sender_id"`
	ReceiverID  string    `db:"receiver_id" json:"receiver_id"`
	Text        string    `db:"text" json:"text"`
	IsRead      bool      `db:"is_read" json:"is_read"`
	IsEdited    bool      `db:"is_edited" json:"is_edited"`
	Reaction    string    `db:"reaction" json:"reaction"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	ReplyToID   *int64    `db:"reply_to_id" json:"reply_to_id"`
	ReplyToText *string   `db:"reply_to_text" json:"reply_to_text"`
}

type ChatContact struct {
	PartnerID     string    `db:"partner_id" json:"partner_id"`
	PartnerName   string    `db:"partner_name" json:"partner_name"`
	PartnerAvatar *string   `db:"partner_avatar" json:"partner_avatar"`
	LastMessage   string    `db:"last_message" json:"last_message"`
	LastMessageAt time.Time `db:"last_message_at" json:"last_message_at"`
	UnreadCount   int       `db:"unread_count" json:"unread_count"`
}

type ChatPreference struct {
	PartnerID string `db:"partner_id" json:"partner_id"`
	IsPinned  bool   `db:"is_pinned" json:"is_pinned"`
	IsBlocked bool   `db:"is_blocked" json:"is_blocked"`
}

type SystemStats struct {
	TotalUsers       int `json:"total_users" db:"total_users"`
	TotalSkills      int `json:"total_skills" db:"total_skills"`
	TotalDeals       int `json:"total_deals" db:"total_deals"`
	CompletedDeals   int `json:"completed_deals" db:"completed_deals"`
	TotalCirculating int `json:"total_circulating" db:"total_circulating"`
	TotalFrozen      int `json:"total_frozen" db:"total_frozen"`
}

type Achievement struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	Icon            string `json:"icon"`
	IsUnlocked      bool   `json:"is_unlocked"`
	CurrentProgress int    `json:"current_progress"`
	TargetProgress  int    `json:"target_progress"`
	IsClaimed       bool   `json:"is_claimed"`
	BonusMinutes    int    `json:"bonus_minutes"`
}

type LeaderboardUser struct {
	ID             string  `json:"id" db:"id"`
	Username       string  `json:"username" db:"username"`
	Avatar         string  `json:"avatar_url" db:"avatar_url"`
	Rating         float64 `json:"rating" db:"rating"`
	ReviewsCount   int     `json:"reviews_count" db:"reviews_count"`
	CompletedDeals int     `json:"completed_deals" db:"completed_deals"`
}

type Report struct {
	ID           string    `json:"id" db:"id"`
	ReporterID   string    `json:"reporter_id" db:"reporter_id"`
	TargetType   string    `json:"target_type" db:"target_type"`
	TargetID     string    `json:"target_id" db:"target_id"`
	Reason       string    `json:"reason" db:"reason"`
	Details      *string   `json:"details" db:"details"`
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	ReporterName string    `json:"reporter_name" db:"reporter_name"`
	TargetInfo   string    `json:"target_info" db:"target_info"`
}
