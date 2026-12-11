package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type TagService struct {
	Queries *sqlcdb.Queries
}

func NewTagService() *TagService {
	return &TagService{Queries: sqlcdb.New(database.Database.Pool)}
}

func (s *TagService) ListTags(ctx context.Context) ([]models.Tag, error) {
	rows, err := s.Queries.ListTags(ctx)
	if err != nil {
		return nil, err
	}
	tags := make([]models.Tag, 0, len(rows))
	for _, r := range rows {
		tags = append(tags, toModelTag(r))
	}
	return tags, nil
}

func (s *TagService) CreateTag(ctx context.Context, tag *models.Tag) error {
	if tag.ID == uuid.Nil {
		tag.ID, _ = uuid.NewV7()
	}
	row, err := s.Queries.CreateTag(ctx, sqlcdb.CreateTagParams{
		ID:                  tag.ID,
		Text:                tag.Text,
		Icon:                tag.Icon,
		Colour:              tag.Colour,
		IconColour:          tag.IconColour,
		IconSecondaryColour: tag.IconSecondaryColour,
	})
	if err != nil {
		return err
	}
	*tag = toModelTag(row)
	return nil
}

func (s *TagService) ListTagsForQuestion(ctx context.Context, questionID uuid.UUID) ([]models.Tag, error) {
	rows, err := s.Queries.ListTagsForQuestion(ctx, questionID)
	if err != nil {
		return nil, err
	}
	tags := make([]models.Tag, 0, len(rows))
	for _, r := range rows {
		tags = append(tags, toModelTag(r))
	}
	return tags, nil
}

// delete-then-reinsert
func (s *TagService) SetQuestionTags(ctx context.Context, questionID uuid.UUID, tagIDs []uuid.UUID) error {
	if err := s.Queries.DeleteQuestionTags(ctx, questionID); err != nil {
		return err
	}
	for _, tagID := range tagIDs {
		if err := s.Queries.CreateQuestionTag(ctx, sqlcdb.CreateQuestionTagParams{
			QuestionID: questionID,
			TagID:      tagID,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *TagService) ListTagsForRound(ctx context.Context, roundID uuid.UUID) ([]models.Tag, error) {
	rows, err := s.Queries.ListTagsForRound(ctx, roundID)
	if err != nil {
		return nil, err
	}
	tags := make([]models.Tag, 0, len(rows))
	for _, r := range rows {
		tags = append(tags, toModelTag(r))
	}
	return tags, nil
}

// delete-then-reinsert
func (s *TagService) SetRoundTags(ctx context.Context, roundID uuid.UUID, tagIDs []uuid.UUID) error {
	if err := s.Queries.DeleteRoundTags(ctx, roundID); err != nil {
		return err
	}
	for _, tagID := range tagIDs {
		if err := s.Queries.CreateRoundTag(ctx, sqlcdb.CreateRoundTagParams{
			RoundID: roundID,
			TagID:   tagID,
		}); err != nil {
			return err
		}
	}
	return nil
}
