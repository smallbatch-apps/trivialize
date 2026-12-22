package services

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

func toTime(t pgtype.Timestamptz) time.Time {
	return t.Time
}

func toTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: !t.IsZero()}
}

func toDeletedAt(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func toNumeric(f float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(strconv.FormatFloat(f, 'f', -1, 64))
	return n
}

func fromNumeric(n pgtype.Numeric) float64 {
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}

// treats uuid.Nil as NULL, for nullable FK-like columns
func toUUID(id uuid.UUID) pgtype.UUID {
	if id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: id, Valid: true}
}

func fromUUID(p pgtype.UUID) uuid.UUID {
	if !p.Valid {
		return uuid.Nil
	}
	return uuid.UUID(p.Bytes)
}

func toLayout(raw []byte) map[string]any {
	layout := map[string]any{}
	if len(raw) == 0 {
		return layout
	}
	_ = json.Unmarshal(raw, &layout)
	return layout
}

func fromLayout(layout map[string]any) []byte {
	if layout == nil {
		return []byte("{}")
	}
	raw, err := json.Marshal(layout)
	if err != nil {
		return []byte("{}")
	}
	return raw
}

func toModelQuestion(q sqlcdb.Question) models.Question {
	return models.Question{
		CustomModel: models.CustomModel{
			ID:        q.ID,
			CreatedAt: toTime(q.CreatedAt),
			UpdatedAt: toTime(q.UpdatedAt),
			DeletedAt: toDeletedAt(q.DeletedAt),
		},
		Text:      q.Text,
		Type:      models.QuestionType(q.Type),
		CompanyID: q.CompanyID,
	}
}

func toModelAnswer(a sqlcdb.Answer) models.Answer {
	return models.Answer{
		CustomModel: models.CustomModel{
			ID:        a.ID,
			CreatedAt: toTime(a.CreatedAt),
			UpdatedAt: toTime(a.UpdatedAt),
			DeletedAt: toDeletedAt(a.DeletedAt),
		},
		Text:       a.Text,
		Points:     fromNumeric(a.Points),
		Sort:       int(a.Sort),
		QuestionID: a.QuestionID,
	}
}

func toModelDocument(d sqlcdb.Document) models.Document {
	return models.Document{
		CustomModel: models.CustomModel{
			ID:        d.ID,
			CreatedAt: toTime(d.CreatedAt),
			UpdatedAt: toTime(d.UpdatedAt),
			DeletedAt: toDeletedAt(d.DeletedAt),
		},
		Title:      d.Title,
		Location:   d.Location,
		TempFile:   d.TempFile,
		FileName:   d.FileName,
		Public:     d.Public,
		Status:     int(d.Status),
		QuestionID: d.QuestionID,
	}
}

func toModelCompany(c sqlcdb.Company) models.Company {
	return models.Company{
		CustomModel: models.CustomModel{
			ID:        c.ID,
			CreatedAt: toTime(c.CreatedAt),
			UpdatedAt: toTime(c.UpdatedAt),
			DeletedAt: toDeletedAt(c.DeletedAt),
		},
		Name: c.Name,
	}
}

func toModelTag(t sqlcdb.Tag) models.Tag {
	return models.Tag{
		ID:                  t.ID,
		Text:                t.Text,
		Icon:                t.Icon,
		Colour:              t.Colour,
		IconColour:          t.IconColour,
		IconSecondaryColour: t.IconSecondaryColour,
	}
}

func toModelUser(u sqlcdb.User) models.User {
	return models.User{
		CustomModel: models.CustomModel{
			ID:        u.ID,
			CreatedAt: toTime(u.CreatedAt),
			UpdatedAt: toTime(u.UpdatedAt),
			DeletedAt: toDeletedAt(u.DeletedAt),
		},
		Name:      u.Name,
		Email:     u.Email,
		Image:     u.Image,
		Password:  u.Password,
		CompanyID: u.CompanyID,
	}
}

func toModelAccount(a sqlcdb.Account) models.Account {
	return models.Account{
		CustomModel: models.CustomModel{
			ID:        a.ID,
			CreatedAt: toTime(a.CreatedAt),
			UpdatedAt: toTime(a.UpdatedAt),
			DeletedAt: toDeletedAt(a.DeletedAt),
		},
		UserID:            a.UserID,
		Provider:          a.Provider,
		ProviderAccountId: a.ProviderAccountID,
		RefreshToken:      a.RefreshToken,
		AccessToken:       a.AccessToken,
		ExpiresAt:         toTime(a.ExpiresAt),
		TokenType:         a.TokenType,
		Scope:             a.Scope,
		IdToken:           a.IDToken,
		SessionState:      a.SessionState,
	}
}

func toModelSeries(s sqlcdb.Series) models.Series {
	return models.Series{
		CustomModel: models.CustomModel{
			ID:        s.ID,
			CreatedAt: toTime(s.CreatedAt),
			UpdatedAt: toTime(s.UpdatedAt),
			DeletedAt: toDeletedAt(s.DeletedAt),
		},
		Name:         s.Name,
		Description:  s.Description,
		PromoImage:   s.PromoImage,
		Location:     s.Location,
		LocationLink: s.LocationLink,
		CompanyID:    s.CompanyID,
		SeriesStatus: models.SeriesStatus(s.SeriesStatus),
	}
}

func toModelEvent(e sqlcdb.Event) models.Event {
	return models.Event{
		CustomModel: models.CustomModel{
			ID:        e.ID,
			CreatedAt: toTime(e.CreatedAt),
			UpdatedAt: toTime(e.UpdatedAt),
			DeletedAt: toDeletedAt(e.DeletedAt),
		},
		Description: e.Description,
		Status:      models.EventStatus(e.Status),
		StartTime:   toTime(e.StartTime),
		SeriesID:    e.SeriesID,
	}
}

func toModelRound(r sqlcdb.Round) models.Round {
	return models.Round{
		CustomModel: models.CustomModel{
			ID:        r.ID,
			CreatedAt: toTime(r.CreatedAt),
			UpdatedAt: toTime(r.UpdatedAt),
			DeletedAt: toDeletedAt(r.DeletedAt),
		},
		Text:          r.Text,
		Sort:          int(r.Sort),
		EventID:       r.EventID,
		CompanyID:     r.CompanyID,
		QuestionCount: int(r.QuestionCount),
	}
}

func toModelQuestionRound(qr sqlcdb.QuestionRound) models.QuestionRound {
	return models.QuestionRound{
		CustomModel: models.CustomModel{
			ID:        qr.ID,
			CreatedAt: toTime(qr.CreatedAt),
			UpdatedAt: toTime(qr.UpdatedAt),
			DeletedAt: toDeletedAt(qr.DeletedAt),
		},
		RoundID:    qr.RoundID,
		QuestionID: qr.QuestionID,
		CompanyID:  qr.CompanyID,
		Sort:       int(qr.Sort),
	}
}

func toModelDeck(d sqlcdb.Deck) models.Deck {
	return models.Deck{
		CustomModel: models.CustomModel{
			ID:        d.ID,
			CreatedAt: toTime(d.CreatedAt),
			UpdatedAt: toTime(d.UpdatedAt),
			DeletedAt: toDeletedAt(d.DeletedAt),
		},
		EventID:   d.EventID,
		CompanyID: d.CompanyID,
	}
}

func toModelSlide(s sqlcdb.Slide) models.Slide {
	return models.Slide{
		CustomModel: models.CustomModel{
			ID:        s.ID,
			CreatedAt: toTime(s.CreatedAt),
			UpdatedAt: toTime(s.UpdatedAt),
			DeletedAt: toDeletedAt(s.DeletedAt),
		},
		DeckID:     s.DeckID,
		CompanyID:  s.CompanyID,
		SlideType:  models.SlideType(s.SlideType),
		Title:      s.Title,
		Body:       s.Body,
		Layout:     toLayout(s.Layout),
		RoundID:    fromUUID(s.RoundID),
		QuestionID: fromUUID(s.QuestionID),
		PrevID:     fromUUID(s.PrevID),
		NextID:     fromUUID(s.NextID),
	}
}

func toModelSubscription(s sqlcdb.Subscription) models.Subscription {
	return models.Subscription{
		CompanyID:      s.CompanyID,
		Status:         s.Status,
		Complimentary:  s.Complimentary,
		PaidUntil:      toTime(s.PaidUntil),
		CustomerID:     s.CustomerID,
		SubscriptionID: s.SubscriptionID,
	}
}
