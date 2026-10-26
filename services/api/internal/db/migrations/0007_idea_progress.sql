-- Live progress for idea batches, shown while the pipeline runs in the
-- background. Holds only public material: approved source names, fact
-- counts, sample approved figures and draft titles with their check state.
alter table idea_batches add column progress jsonb;

-- One running batch per workspace keeps generation bounded.
create unique index idea_batches_one_running on idea_batches (workspace_id) where status = 'running';
