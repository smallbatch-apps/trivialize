package services

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type SlideService struct {
	Queries *sqlcdb.Queries
}

func NewSlideService() *SlideService {
	return &SlideService{Queries: sqlcdb.New(database.Database.Pool)}
}

// second return is the head slide's ID
func (s *SlideService) loadMap(ctx context.Context, deckID, companyID uuid.UUID) (map[uuid.UUID]models.Slide, uuid.UUID, error) {
	rows, err := s.Queries.ListSlidesForDeck(ctx, sqlcdb.ListSlidesForDeckParams{DeckID: deckID, CompanyID: companyID})
	if err != nil {
		return nil, uuid.Nil, err
	}

	byID := make(map[uuid.UUID]models.Slide, len(rows))
	var headID uuid.UUID
	for _, r := range rows {
		slide := toModelSlide(r)
		byID[slide.ID] = slide
		if slide.PrevID == uuid.Nil {
			headID = slide.ID
		}
	}
	return byID, headID, nil
}

func (s *SlideService) ListOrdered(ctx context.Context, deckID, companyID uuid.UUID) ([]models.Slide, error) {
	byID, headID, err := s.loadMap(ctx, deckID, companyID)
	if err != nil {
		return nil, err
	}

	ordered := make([]models.Slide, 0, len(byID))
	for id := headID; id != uuid.Nil; {
		slide, ok := byID[id]
		if !ok {
			break
		}
		ordered = append(ordered, slide)
		id = slide.NextID
	}
	return ordered, nil
}

func (s *SlideService) Update(ctx context.Context, id, companyID uuid.UUID, title, body string) (models.Slide, error) {
	row, err := s.Queries.UpdateSlide(ctx, sqlcdb.UpdateSlideParams{ID: id, CompanyID: companyID, Title: title, Body: body})
	if err != nil {
		return models.Slide{}, err
	}
	return toModelSlide(row), nil
}

func (s *SlideService) UpdateLayout(ctx context.Context, id, companyID uuid.UUID, layout map[string]any) (models.Slide, error) {
	row, err := s.Queries.UpdateSlideLayout(ctx, sqlcdb.UpdateSlideLayoutParams{ID: id, CompanyID: companyID, Layout: fromLayout(layout)})
	if err != nil {
		return models.Slide{}, err
	}
	return toModelSlide(row), nil
}

// uuid.Nil afterID means insert at the head
func (s *SlideService) InsertAfter(
	ctx context.Context,
	deckID, companyID, afterID uuid.UUID,
	slideType models.SlideType,
	title, body string,
) (models.Slide, error) {
	byID, headID, err := s.loadMap(ctx, deckID, companyID)
	if err != nil {
		return models.Slide{}, err
	}

	var newPrev, newNext uuid.UUID
	if afterID == uuid.Nil {
		newNext = headID
	} else {
		after, ok := byID[afterID]
		if !ok {
			return models.Slide{}, errors.New("target slide not found")
		}
		newPrev = afterID
		newNext = after.NextID
	}

	id, err := uuid.NewV7()
	if err != nil {
		return models.Slide{}, err
	}

	tx, err := database.Database.Pool.Begin(ctx)
	if err != nil {
		return models.Slide{}, err
	}
	defer tx.Rollback(ctx)
	queries := sqlcdb.New(tx)

	row, err := queries.CreateSlide(ctx, sqlcdb.CreateSlideParams{
		ID:        id,
		DeckID:    deckID,
		CompanyID: companyID,
		SlideType: int32(slideType),
		Title:     title,
		Body:      body,
		PrevID:    toUUID(newPrev),
		NextID:    toUUID(newNext),
	})
	if err != nil {
		return models.Slide{}, err
	}

	if newPrev != uuid.Nil {
		if err := queries.UpdateSlideLinks(ctx, sqlcdb.UpdateSlideLinksParams{
			PrevID: toUUID(byID[newPrev].PrevID), NextID: toUUID(id), ID: newPrev, CompanyID: companyID,
		}); err != nil {
			return models.Slide{}, err
		}
	}
	if newNext != uuid.Nil {
		if err := queries.UpdateSlideLinks(ctx, sqlcdb.UpdateSlideLinksParams{
			PrevID: toUUID(id), NextID: toUUID(byID[newNext].NextID), ID: newNext, CompanyID: companyID,
		}); err != nil {
			return models.Slide{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return models.Slide{}, err
	}
	return toModelSlide(row), nil
}

// uuid.Nil afterID means move to the head
func (s *SlideService) Move(ctx context.Context, companyID, slideID, afterID uuid.UUID) error {
	target, err := s.Queries.GetSlide(ctx, sqlcdb.GetSlideParams{ID: slideID, CompanyID: companyID})
	if err != nil {
		return err
	}

	byID, headID, err := s.loadMap(ctx, target.DeckID, companyID)
	if err != nil {
		return err
	}
	curr, ok := byID[slideID]
	if !ok {
		return errors.New("slide not found")
	}

	oldPrev, oldNext := curr.PrevID, curr.NextID

	if oldPrev != uuid.Nil {
		p := byID[oldPrev]
		p.NextID = oldNext
		byID[oldPrev] = p
	}
	if oldNext != uuid.Nil {
		n := byID[oldNext]
		n.PrevID = oldPrev
		byID[oldNext] = n
	}

	newHead := headID
	if headID == slideID {
		newHead = oldNext
	}

	var newPrev, newNext uuid.UUID
	if afterID == uuid.Nil {
		newNext = newHead
	} else {
		after, ok := byID[afterID]
		if !ok {
			return errors.New("target slide not found")
		}
		newPrev = afterID
		newNext = after.NextID
	}

	curr.PrevID, curr.NextID = newPrev, newNext
	byID[slideID] = curr
	if newPrev != uuid.Nil {
		p := byID[newPrev]
		p.NextID = slideID
		byID[newPrev] = p
	}
	if newNext != uuid.Nil {
		n := byID[newNext]
		n.PrevID = slideID
		byID[newNext] = n
	}

	touched := map[uuid.UUID]bool{slideID: true}
	for _, id := range []uuid.UUID{oldPrev, oldNext, newPrev, newNext} {
		if id != uuid.Nil {
			touched[id] = true
		}
	}

	tx, err := database.Database.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	queries := sqlcdb.New(tx)
	for id := range touched {
		slide := byID[id]
		if err := queries.UpdateSlideLinks(ctx, sqlcdb.UpdateSlideLinksParams{
			PrevID: toUUID(slide.PrevID), NextID: toUUID(slide.NextID), ID: id, CompanyID: companyID,
		}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *SlideService) Delete(ctx context.Context, companyID, slideID uuid.UUID) error {
	target, err := s.Queries.GetSlide(ctx, sqlcdb.GetSlideParams{ID: slideID, CompanyID: companyID})
	if err != nil {
		return err
	}

	byID, _, err := s.loadMap(ctx, target.DeckID, companyID)
	if err != nil {
		return err
	}
	curr, ok := byID[slideID]
	if !ok {
		return errors.New("slide not found")
	}

	tx, err := database.Database.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	queries := sqlcdb.New(tx)

	if curr.PrevID != uuid.Nil {
		if err := queries.UpdateSlideLinks(ctx, sqlcdb.UpdateSlideLinksParams{
			PrevID: toUUID(byID[curr.PrevID].PrevID), NextID: toUUID(curr.NextID), ID: curr.PrevID, CompanyID: companyID,
		}); err != nil {
			return err
		}
	}
	if curr.NextID != uuid.Nil {
		if err := queries.UpdateSlideLinks(ctx, sqlcdb.UpdateSlideLinksParams{
			PrevID: toUUID(curr.PrevID), NextID: toUUID(byID[curr.NextID].NextID), ID: curr.NextID, CompanyID: companyID,
		}); err != nil {
			return err
		}
	}
	if err := queries.SoftDeleteSlide(ctx, sqlcdb.SoftDeleteSlideParams{ID: slideID, CompanyID: companyID}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *SlideService) DeleteAllForDeck(ctx context.Context, deckID, companyID uuid.UUID) error {
	return s.Queries.SoftDeleteSlidesForDeck(ctx, sqlcdb.SoftDeleteSlidesForDeckParams{DeckID: deckID, CompanyID: companyID})
}

// only runs when the deck has no slides yet
func (s *SlideService) GenerateForEvent(ctx context.Context, eventID, companyID uuid.UUID) ([]models.Slide, error) {
	eventService := NewEventService()
	event, err := eventService.Get(ctx, eventID, companyID)
	if err != nil {
		return nil, errors.New("unauthorized: event does not belong to company")
	}

	seriesService := NewSeriesService()
	series, err := seriesService.Get(ctx, event.SeriesID, companyID)
	if err != nil {
		return nil, err
	}

	deckService := NewDeckService()
	deck, err := deckService.GetForEvent(ctx, eventID, companyID)
	if err != nil {
		deck, err = deckService.Create(ctx, eventID, companyID)
		if err != nil {
			return nil, err
		}
	}

	existing, err := s.ListOrdered(ctx, deck.ID, companyID)
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return nil, errors.New("deck already has slides")
	}

	rounds, err := NewQuestionRoundService().GetQuestionRoundsForEvent(ctx, eventID, companyID)
	if err != nil {
		return nil, err
	}

	questionService := NewQuestionService()
	specs := []slideSpec{eventTitleSpec(event, series)}
	for i, round := range rounds {
		roundNum := i + 1
		specs = append(specs, roundTitleSpec(round, roundNum))

		questions := make([]models.Question, 0, len(round.Questions))
		for _, qr := range round.Questions {
			question, err := questionService.GetQuestion(ctx, qr.Question.ID, companyID)
			if err != nil {
				return nil, err
			}
			questions = append(questions, question)
		}

		layouts := make([]map[string]any, len(questions))
		for i, question := range questions {
			layouts[i] = defaultImageLayout(question)
		}

		for i, question := range questions {
			specs = append(specs, questionSpec(round, question, layouts[i]))
		}
		specs = append(specs, pensDownSpec(round))
		specs = append(specs, answersIntroSpec(round, roundNum))
		for i, question := range questions {
			specs = append(specs, questionSpec(round, question, layouts[i]))
			specs = append(specs, answerSpec(round, question, layouts[i]))
		}
	}

	return s.bulkInsert(ctx, deck.ID, companyID, specs)
}

type slideSpec struct {
	SlideType  models.SlideType
	Title      string
	Body       string
	Layout     map[string]any
	RoundID    uuid.UUID
	QuestionID uuid.UUID
}

func eventTitleSpec(event models.Event, series models.Series) slideSpec {
	subtitle := event.StartTime.Format("Mon, 2 Jan 2006")
	if series.Location != "" {
		subtitle = subtitle + " · " + series.Location
	}
	return slideSpec{SlideType: models.SlideTypeEventTitle, Title: event.Description, Body: subtitle}
}

func roundTitleSpec(round models.Round, roundNum int) slideSpec {
	return slideSpec{
		SlideType: models.SlideTypeRoundTitle,
		Title:     fmt.Sprintf("Round %d", roundNum),
		Body:      round.Text,
		RoundID:   round.ID,
	}
}

func pensDownSpec(round models.Round) slideSpec {
	return slideSpec{SlideType: models.SlideTypePensDown, Title: "Pens down!", RoundID: round.ID}
}

func answersIntroSpec(round models.Round, roundNum int) slideSpec {
	return slideSpec{
		SlideType: models.SlideTypeAnswersIntro,
		Title:     fmt.Sprintf("Round %d Answers", roundNum),
		RoundID:   round.ID,
	}
}

func questionSpec(round models.Round, question models.Question, layout map[string]any) slideSpec {
	return slideSpec{
		SlideType:  models.SlideTypeQuestion,
		Title:      question.Text,
		Body:       questionOptionsBody(question),
		Layout:     layout,
		RoundID:    round.ID,
		QuestionID: question.ID,
	}
}

var imageExtensions = []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}

func isImageDocument(doc models.Document) bool {
	name := strings.ToLower(doc.FileName)
	if name == "" {
		name = strings.ToLower(doc.Location)
	}
	for _, ext := range imageExtensions {
		if strings.HasSuffix(name, ext) {
			return true
		}
	}
	return false
}

// picks the first attached image, if any, and defaults it to a vertical split on a random side
func defaultImageLayout(question models.Question) map[string]any {
	for _, doc := range question.Documents {
		if !isImageDocument(doc) {
			continue
		}
		side := "left"
		if rand.Intn(2) == 1 {
			side = "right"
		}
		return map[string]any{
			"split":         "vertical",
			"question_side": side,
			"images":        []string{doc.ID.String()},
		}
	}
	return nil
}

func answerSpec(round models.Round, question models.Question, layout map[string]any) slideSpec {
	correct := correctAnswers(question)
	title := ""
	body := ""
	// a single answer is the headline; multiple read better as a list, same as everywhere else
	if len(correct) > 1 {
		body = strings.Join(correct, "\n")
	} else {
		title = strings.Join(correct, "\n")
	}
	return slideSpec{
		SlideType:  models.SlideTypeAnswer,
		Title:      title,
		Body:       body,
		Layout:     layout,
		RoundID:    round.ID,
		QuestionID: question.ID,
	}
}

func questionOptionsBody(question models.Question) string {
	switch question.Type {
	case models.QuestionTypeMultipleChoice:
		// fewer than 2 options isn't a real choice, and would just leak the answer
		if len(question.Answers) < 2 {
			return ""
		}
		answers := append([]models.Answer(nil), question.Answers...)
		sort.Slice(answers, func(i, j int) bool { return answers[i].Sort < answers[j].Sort })
		texts := make([]string, len(answers))
		for i, a := range answers {
			texts[i] = a.Text
		}
		return strings.Join(texts, "\n")
	case models.QuestionTypeTrueFalse:
		return "True or False?"
	default:
		return ""
	}
}

// points > 0 = accepted, per the app-wide convention
func correctAnswers(question models.Question) []string {
	var correct []string
	for _, a := range question.Answers {
		if a.Points > 0 {
			correct = append(correct, a.Text)
		}
	}
	return correct
}

func (s *SlideService) bulkInsert(ctx context.Context, deckID, companyID uuid.UUID, specs []slideSpec) ([]models.Slide, error) {
	ids := make([]uuid.UUID, len(specs))
	for i := range specs {
		id, err := uuid.NewV7()
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}

	tx, err := database.Database.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	queries := sqlcdb.New(tx)
	slides := make([]models.Slide, len(specs))
	for i, spec := range specs {
		var prevID, nextID uuid.UUID
		if i > 0 {
			prevID = ids[i-1]
		}
		if i < len(specs)-1 {
			nextID = ids[i+1]
		}

		row, err := queries.CreateSlide(ctx, sqlcdb.CreateSlideParams{
			ID:         ids[i],
			DeckID:     deckID,
			CompanyID:  companyID,
			SlideType:  int32(spec.SlideType),
			Title:      spec.Title,
			Body:       spec.Body,
			RoundID:    toUUID(spec.RoundID),
			QuestionID: toUUID(spec.QuestionID),
			PrevID:     toUUID(prevID),
			NextID:     toUUID(nextID),
		})
		if err != nil {
			return nil, err
		}
		slide := toModelSlide(row)

		if len(spec.Layout) > 0 {
			row, err = queries.UpdateSlideLayout(ctx, sqlcdb.UpdateSlideLayoutParams{
				ID:        ids[i],
				CompanyID: companyID,
				Layout:    fromLayout(spec.Layout),
			})
			if err != nil {
				return nil, err
			}
			slide = toModelSlide(row)
		}

		slides[i] = slide
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return slides, nil
}
