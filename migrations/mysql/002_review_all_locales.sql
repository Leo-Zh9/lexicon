-- The review table can show every locale of a release at once; these keep
-- that view ordered and filtered by index.
ALTER TABLE work_items
  ADD KEY ix_wi_all_order (release_id, ordinal, locale),
  ADD KEY ix_wi_all_status (release_id, status, ordinal),
  ADD KEY ix_wi_all_validation (release_id, validation_status, ordinal);
