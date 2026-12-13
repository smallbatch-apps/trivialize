ALTER TABLE questions
    ADD CONSTRAINT questions_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE CASCADE;

ALTER TABLE users
    DROP CONSTRAINT users_company_id_fkey,
    ADD CONSTRAINT users_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE CASCADE;

ALTER TABLE series
    DROP CONSTRAINT series_company_id_fkey,
    ADD CONSTRAINT series_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE CASCADE;

ALTER TABLE answers
    DROP CONSTRAINT answers_question_id_fkey,
    ADD CONSTRAINT answers_question_id_fkey FOREIGN KEY (question_id) REFERENCES questions (id) ON DELETE CASCADE;

ALTER TABLE documents
    DROP CONSTRAINT documents_question_id_fkey,
    ADD CONSTRAINT documents_question_id_fkey FOREIGN KEY (question_id) REFERENCES questions (id) ON DELETE CASCADE;

ALTER TABLE events
    DROP CONSTRAINT events_series_id_fkey,
    ADD CONSTRAINT events_series_id_fkey FOREIGN KEY (series_id) REFERENCES series (id) ON DELETE CASCADE;

ALTER TABLE question_tags
    DROP CONSTRAINT question_tags_question_id_fkey,
    DROP CONSTRAINT question_tags_tag_id_fkey,
    ADD CONSTRAINT question_tags_question_id_fkey FOREIGN KEY (question_id) REFERENCES questions (id) ON DELETE CASCADE,
    ADD CONSTRAINT question_tags_tag_id_fkey FOREIGN KEY (tag_id) REFERENCES tags (id) ON DELETE CASCADE;

ALTER TABLE rounds
    DROP CONSTRAINT rounds_company_id_fkey,
    DROP CONSTRAINT rounds_event_id_fkey,
    ADD CONSTRAINT rounds_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE CASCADE,
    ADD CONSTRAINT rounds_event_id_fkey FOREIGN KEY (event_id) REFERENCES events (id) ON DELETE CASCADE;

ALTER TABLE round_tags
    DROP CONSTRAINT round_tags_round_id_fkey,
    DROP CONSTRAINT round_tags_tag_id_fkey,
    ADD CONSTRAINT round_tags_round_id_fkey FOREIGN KEY (round_id) REFERENCES rounds (id) ON DELETE CASCADE,
    ADD CONSTRAINT round_tags_tag_id_fkey FOREIGN KEY (tag_id) REFERENCES tags (id) ON DELETE CASCADE;

ALTER TABLE question_rounds
    DROP CONSTRAINT question_rounds_company_id_fkey,
    DROP CONSTRAINT question_rounds_question_id_fkey,
    DROP CONSTRAINT question_rounds_round_id_fkey,
    ADD CONSTRAINT question_rounds_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE CASCADE,
    ADD CONSTRAINT question_rounds_question_id_fkey FOREIGN KEY (question_id) REFERENCES questions (id) ON DELETE CASCADE,
    ADD CONSTRAINT question_rounds_round_id_fkey FOREIGN KEY (round_id) REFERENCES rounds (id) ON DELETE CASCADE;

ALTER TABLE decks
    DROP CONSTRAINT decks_company_id_fkey,
    DROP CONSTRAINT decks_event_id_fkey,
    ADD CONSTRAINT decks_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE CASCADE,
    ADD CONSTRAINT decks_event_id_fkey FOREIGN KEY (event_id) REFERENCES events (id) ON DELETE CASCADE;

ALTER TABLE slides
    DROP CONSTRAINT slides_company_id_fkey,
    DROP CONSTRAINT slides_deck_id_fkey,
    DROP CONSTRAINT slides_question_id_fkey,
    DROP CONSTRAINT slides_round_id_fkey,
    ADD CONSTRAINT slides_company_id_fkey FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE CASCADE,
    ADD CONSTRAINT slides_deck_id_fkey FOREIGN KEY (deck_id) REFERENCES decks (id) ON DELETE CASCADE,
    ADD CONSTRAINT slides_question_id_fkey FOREIGN KEY (question_id) REFERENCES questions (id) ON DELETE SET NULL,
    ADD CONSTRAINT slides_round_id_fkey FOREIGN KEY (round_id) REFERENCES rounds (id) ON DELETE SET NULL;
