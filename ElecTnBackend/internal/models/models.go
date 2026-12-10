package models

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	UUID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"uuid"`
	Email       string         `gorm:"uniqueIndex;not null" json:"email"`
	Name        string         `gorm:"not null" json:"name"`
	IsAdmin     bool           `gorm:"default:false" json:"is_admin"`
	LastLoginAt *time.Time     `json:"last_login_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	CreatedElections []Election         `gorm:"foreignKey:CreatedByUUID" json:"-"`
	Candidacies      []Candidacy        `gorm:"foreignKey:UserUUID" json:"-"`
	VoteTrackings    []UserVoteTracking `gorm:"foreignKey:UserUUID" json:"-"`
	GroupMemberships []UserGroupMember  `gorm:"foreignKey:UserUUID" json:"-"`
}

// UserGroup is a reusable list of people used to restrict who may vote in or
// submit a candidacy for an election. It is distinct from ElectionGroup, which
// represents a club with one election per role.
type UserGroup struct {
	UUID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"uuid"`
	Name          string         `gorm:"not null;uniqueIndex" json:"name"`
	Description   string         `gorm:"type:text" json:"description"`
	CreatedByUUID uuid.UUID      `gorm:"type:uuid;not null" json:"created_by_uuid"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Creator User              `gorm:"foreignKey:CreatedByUUID" json:"-"`
	Members []UserGroupMember `gorm:"foreignKey:UserGroupUUID" json:"-"`
}

type UserGroupMember struct {
	UUID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"uuid"`
	UserGroupUUID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_group_member,priority:1" json:"user_group_uuid"`
	UserUUID      uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_group_member,priority:2" json:"user_uuid"`
	CreatedAt     time.Time `json:"created_at"`

	// Relations
	UserGroup UserGroup `gorm:"foreignKey:UserGroupUUID" json:"-"`
	User      User      `gorm:"foreignKey:UserUUID" json:"-"`
}

// Audience kinds. An election with no audience row of a given kind is open to
// everyone for that action; otherwise only members of the referenced groups are
// allowed.
const (
	AudienceKindVote      = "vote"
	AudienceKindCandidacy = "candidacy"
)

type ElectionAudience struct {
	UUID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"uuid"`
	ElectionUUID  uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_election_audience,priority:1" json:"election_uuid"`
	UserGroupUUID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_election_audience,priority:2" json:"user_group_uuid"`
	Kind          string    `gorm:"type:varchar(16);not null;uniqueIndex:idx_election_audience,priority:3" json:"kind"`
	CreatedAt     time.Time `json:"created_at"`

	// Relations
	Election  Election  `gorm:"foreignKey:ElectionUUID" json:"-"`
	UserGroup UserGroup `gorm:"foreignKey:UserGroupUUID" json:"-"`
}

// Election group roles. A club election group always contains one election per role.
const (
	RolePresident = "president"
	RoleSecretary = "secretary"
	RoleTreasurer = "treasurer"
)

// GroupRole describes one of the elections created for a club group.
type GroupRole struct {
	Key   string
	Label string
}

// GroupRoles is the fixed, ordered list of roles for a club election group.
var GroupRoles = []GroupRole{
	{Key: RolePresident, Label: "Président"},
	{Key: RoleSecretary, Label: "Secrétaire"},
	{Key: RoleTreasurer, Label: "Trésorier"},
}

type ElectionGroup struct {
	UUID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"uuid"`
	Title         string         `gorm:"not null" json:"title"`
	Description   string         `gorm:"type:text" json:"description"`
	CreatedByUUID uuid.UUID      `gorm:"type:uuid;not null" json:"created_by_uuid"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Creator   User       `gorm:"foreignKey:CreatedByUUID" json:"-"`
	Elections []Election `gorm:"foreignKey:GroupUUID" json:"elections,omitempty"`
}

type Election struct {
	UUID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"uuid"`
	Title         string    `gorm:"not null" json:"title"`
	Description   string    `gorm:"type:text" json:"description"`
	IsOpen        bool      `gorm:"default:false" json:"is_open"`
	IsLiveResults bool      `gorm:"default:false" json:"is_live_results"`
	// HasBeenOpened records that the election was opened at least once. Once
	// true, closing the vote ends the candidacy phase for good: an election is
	// either in preparation (candidacies) or closed, never back to preparation.
	HasBeenOpened bool `gorm:"default:false" json:"has_been_opened"`
	// OpensAt and ClosesAt schedule automatic transitions. They are one-shot:
	// the scheduler clears the corresponding field once it has fired.
	OpensAt  *time.Time `gorm:"index" json:"opens_at,omitempty"`
	ClosesAt *time.Time `gorm:"index" json:"closes_at,omitempty"`
	// CandidacyOpensAt delays the start of the candidacy period. It has no
	// end date of its own: the first opening of the vote ends candidacies.
	// A nil value means candidates may apply immediately.
	CandidacyOpensAt *time.Time `json:"candidacy_opens_at,omitempty"`
	// ManualCandidacies means the organiser creates the candidates (entities
	// without an account) instead of letting users submit a candidacy.
	ManualCandidacies bool           `gorm:"default:false" json:"manual_candidacies"`
	CreatedByUUID     uuid.UUID      `gorm:"type:uuid;not null" json:"created_by_uuid"`
	GroupUUID         *uuid.UUID     `gorm:"type:uuid;index" json:"group_uuid,omitempty"`
	Role              string         `gorm:"type:varchar(32)" json:"role,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Creator       User               `gorm:"foreignKey:CreatedByUUID" json:"-"`
	Group         *ElectionGroup     `gorm:"foreignKey:GroupUUID" json:"-"`
	Candidacies   []Candidacy        `gorm:"foreignKey:ElectionUUID" json:"-"`
	VoteTrackings []UserVoteTracking `gorm:"foreignKey:ElectionUUID" json:"-"`
	VoteCounts    []VoteCount        `gorm:"foreignKey:ElectionUUID" json:"-"`
	Audiences     []ElectionAudience `gorm:"foreignKey:ElectionUUID" json:"-"`
}

type Candidacy struct {
	UUID uuid.UUID `gorm:"type:uuid;primaryKey" json:"uuid"`
	// UserUUID is nil for a candidacy created manually by the organiser. The
	// partial unique index still allows several NULL users in one election.
	UserUUID     *uuid.UUID `gorm:"type:uuid;uniqueIndex:idx_candidacy_election_user,where:deleted_at IS NULL" json:"user_uuid,omitempty"`
	ElectionUUID uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:idx_candidacy_election_user,where:deleted_at IS NULL" json:"election_uuid"`
	// Name is only set for manual candidacies, whose uniqueness per election is
	// enforced by idx_candidacy_election_manual_name (a partial index on
	// LOWER(name) that GORM cannot express in a struct tag).
	Name      string         `gorm:"type:varchar(255);not null;default:''" json:"name"`
	Message   string         `gorm:"type:text" json:"message"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	User       *User          `gorm:"foreignKey:UserUUID" json:"-"`
	Election   Election       `gorm:"foreignKey:ElectionUUID" json:"-"`
	VoteCounts []VoteCount    `gorm:"foreignKey:CandidacyUUID" json:"-"`
	Logo       *CandidacyLogo `gorm:"foreignKey:CandidacyUUID" json:"-"`
}

// CandidacyLogo stores an organiser-uploaded logo for a manually created
// candidate. It lives in a separate table so candidate lists never load the
// image bytes.
type CandidacyLogo struct {
	CandidacyUUID uuid.UUID `gorm:"type:uuid;primaryKey" json:"candidacy_uuid"`
	Data          []byte    `gorm:"type:bytea;not null" json:"-"`
	ContentType   string    `gorm:"type:varchar(64);not null" json:"content_type"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UserVoteTracking struct {
	UUID         uuid.UUID      `gorm:"type:uuid;primaryKey" json:"uuid"`
	ElectionUUID uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:idx_election_user" json:"election_uuid"`
	UserUUID     uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:idx_election_user" json:"user_uuid"`
	IsBlank      bool           `gorm:"default:false" json:"is_blank"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Election Election `gorm:"foreignKey:ElectionUUID" json:"-"`
	User     User     `gorm:"foreignKey:UserUUID" json:"-"`
}

type VoteCount struct {
	UUID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"uuid"`
	ElectionUUID  uuid.UUID `gorm:"type:uuid;not null" json:"election_uuid"`
	CandidacyUUID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_election_candidacy" json:"candidacy_uuid"`
	VoteCount     int       `gorm:"default:0" json:"vote_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// Relations
	Election  Election  `gorm:"foreignKey:ElectionUUID" json:"-"`
	Candidacy Candidacy `gorm:"foreignKey:CandidacyUUID" json:"-"`
}

// BlankVoteCount stores the number of blank votes for an election. Keeping it
// in its own row rather than as an elections column means concurrent blank
// votes only contend on this row and never upgrade the election lock.
type BlankVoteCount struct {
	ElectionUUID uuid.UUID `gorm:"type:uuid;primaryKey" json:"election_uuid"`
	VoteCount    int       `gorm:"default:0" json:"vote_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// Relations
	Election Election `gorm:"foreignKey:ElectionUUID" json:"-"`
}

// Email campaign states. A campaign is queued when the admin submits it,
// sending while the worker walks its recipients, then completed (possibly with
// some failures) or failed when nothing could be sent at all.
const (
	EmailCampaignStatusQueued    = "queued"
	EmailCampaignStatusSending   = "sending"
	EmailCampaignStatusCompleted = "completed"
	EmailCampaignStatusFailed    = "failed"
)

const (
	EmailRecipientStatusPending = "pending"
	EmailRecipientStatusSent    = "sent"
	EmailRecipientStatusFailed  = "failed"
)

// EmailCampaign is one announcement request. The rendered bodies live on the
// recipients so the worker can resume after a restart and the exact message a
// user received stays auditable.
type EmailCampaign struct {
	UUID            uuid.UUID  `gorm:"type:uuid;primaryKey" json:"uuid"`
	Subject         string     `gorm:"type:text;not null" json:"subject"`
	Intro           string     `gorm:"type:text;not null;default:''" json:"intro"`
	CreatedByUUID   uuid.UUID  `gorm:"type:uuid;not null" json:"created_by_uuid"`
	Status          string     `gorm:"type:varchar(16);not null;default:'queued'" json:"status"`
	TotalRecipients int        `gorm:"not null;default:0" json:"total_recipients"`
	SentCount       int        `gorm:"not null;default:0" json:"sent_count"`
	FailedCount     int        `gorm:"not null;default:0" json:"failed_count"`
	LastError       string     `gorm:"type:text;not null;default:''" json:"last_error"`
	CreatedAt       time.Time  `json:"created_at"`
	StartedAt       *time.Time `json:"started_at,omitempty"`
	FinishedAt      *time.Time `json:"finished_at,omitempty"`

	// Relations
	Creator    User                     `gorm:"foreignKey:CreatedByUUID" json:"-"`
	Elections  []EmailCampaignElection  `gorm:"foreignKey:CampaignUUID" json:"-"`
	Recipients []EmailCampaignRecipient `gorm:"foreignKey:CampaignUUID" json:"-"`
}

// EmailCampaignElection records which elections the admin selected.
type EmailCampaignElection struct {
	CampaignUUID uuid.UUID `gorm:"type:uuid;primaryKey" json:"campaign_uuid"`
	ElectionUUID uuid.UUID `gorm:"type:uuid;primaryKey" json:"election_uuid"`

	// Relations
	Campaign EmailCampaign `gorm:"foreignKey:CampaignUUID" json:"-"`
	Election Election      `gorm:"foreignKey:ElectionUUID" json:"-"`
}

// EmailCampaignRecipient is one user's personalised message. Email is copied so
// changing the account later cannot redirect an already queued campaign.
type EmailCampaignRecipient struct {
	UUID         uuid.UUID  `gorm:"type:uuid;primaryKey" json:"uuid"`
	CampaignUUID uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:idx_email_campaign_recipient" json:"campaign_uuid"`
	UserUUID     uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:idx_email_campaign_recipient" json:"user_uuid"`
	Email        string     `gorm:"type:text;not null" json:"email"`
	Status       string     `gorm:"type:varchar(16);not null;default:'pending'" json:"status"`
	HTMLBody     string     `gorm:"type:text;not null;default:''" json:"-"`
	TextBody     string     `gorm:"type:text;not null;default:''" json:"-"`
	LastError    string     `gorm:"type:text;not null;default:''" json:"last_error"`
	SentAt       *time.Time `json:"sent_at,omitempty"`

	// Relations
	Campaign EmailCampaign `gorm:"foreignKey:CampaignUUID" json:"-"`
	User     User          `gorm:"foreignKey:UserUUID" json:"-"`
}

// BeforeSave normalises emails so lookups and the unique index are not
// sensitive to the casing entered by an administrator or returned by Google.
func (u *User) BeforeSave(tx *gorm.DB) error {
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	return nil
}

// BeforeCreate hook to generate UUID for User
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.UUID == uuid.Nil {
		u.UUID = uuid.New()
	}
	return nil
}

// BeforeCreate hook to generate UUID for UserGroup
func (g *UserGroup) BeforeCreate(tx *gorm.DB) error {
	if g.UUID == uuid.Nil {
		g.UUID = uuid.New()
	}
	return nil
}

// BeforeCreate hook to generate UUID for UserGroupMember
func (m *UserGroupMember) BeforeCreate(tx *gorm.DB) error {
	if m.UUID == uuid.Nil {
		m.UUID = uuid.New()
	}
	return nil
}

// BeforeCreate hook to generate UUID for ElectionAudience
func (a *ElectionAudience) BeforeCreate(tx *gorm.DB) error {
	if a.UUID == uuid.Nil {
		a.UUID = uuid.New()
	}
	return nil
}

// BeforeCreate hook to generate UUID for Election
func (e *Election) BeforeCreate(tx *gorm.DB) error {
	if e.UUID == uuid.Nil {
		e.UUID = uuid.New()
	}
	return nil
}

// BeforeCreate hook to generate UUID for ElectionGroup
func (g *ElectionGroup) BeforeCreate(tx *gorm.DB) error {
	if g.UUID == uuid.Nil {
		g.UUID = uuid.New()
	}
	return nil
}

// BeforeCreate hook to generate UUID for Candidacy
func (c *Candidacy) BeforeCreate(tx *gorm.DB) error {
	if c.UUID == uuid.Nil {
		c.UUID = uuid.New()
	}
	return nil
}

// BeforeCreate hook to generate UUID for UserVoteTracking
func (uvt *UserVoteTracking) BeforeCreate(tx *gorm.DB) error {
	if uvt.UUID == uuid.Nil {
		uvt.UUID = uuid.New()
	}
	return nil
}

// BeforeCreate hook to generate UUID for VoteCount
func (vc *VoteCount) BeforeCreate(tx *gorm.DB) error {
	if vc.UUID == uuid.Nil {
		vc.UUID = uuid.New()
	}
	return nil
}

// BeforeCreate hook to generate UUID for EmailCampaign
func (c *EmailCampaign) BeforeCreate(tx *gorm.DB) error {
	if c.UUID == uuid.Nil {
		c.UUID = uuid.New()
	}
	return nil
}

// BeforeCreate hook to generate UUID for EmailCampaignRecipient
func (r *EmailCampaignRecipient) BeforeCreate(tx *gorm.DB) error {
	if r.UUID == uuid.Nil {
		r.UUID = uuid.New()
	}
	return nil
}

// TableName method for custom table names if needed
func (User) TableName() string {
	return "users"
}

func (Election) TableName() string {
	return "elections"
}

func (ElectionGroup) TableName() string {
	return "election_groups"
}

func (UserGroup) TableName() string {
	return "user_groups"
}

func (UserGroupMember) TableName() string {
	return "user_group_members"
}

func (ElectionAudience) TableName() string {
	return "election_audiences"
}

func (Candidacy) TableName() string {
	return "candidacies"
}

func (CandidacyLogo) TableName() string {
	return "candidacy_logos"
}

func (UserVoteTracking) TableName() string {
	return "user_vote_trackings"
}

func (VoteCount) TableName() string {
	return "vote_counts"
}

func (BlankVoteCount) TableName() string {
	return "blank_vote_counts"
}

func (EmailCampaign) TableName() string {
	return "email_campaigns"
}

func (EmailCampaignElection) TableName() string {
	return "email_campaign_elections"
}

func (EmailCampaignRecipient) TableName() string {
	return "email_campaign_recipients"
}
