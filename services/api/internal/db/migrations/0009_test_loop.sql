-- The two-week test loop (PRD P07, P09): an experiment carries its steps as a
-- checklist, a numeric target read from "K of N <buyers> pay", the first
-- message to send and the assumption it tests. Founders track the people they
-- contact on a scoreboard; notes from those conversations are ordinary private
-- evidence linked to the test. Contacts are labels the founder chooses
-- (initials, a nickname); no phone numbers or emails are asked for.

alter table experiments add constraint experiments_id_workspace unique (id, workspace_id);
alter table assumptions add constraint assumptions_id_workspace unique (id, workspace_id);

alter table experiments
  add column assumption_id    uuid,
  add column steps            jsonb not null default '[]'::jsonb check (jsonb_typeof(steps) = 'array' and jsonb_array_length(steps) <= 8),
  add column target_successes integer check (target_successes between 1 and 1000),
  add column target_contacts  integer check (target_contacts between 1 and 1000),
  add column first_message    text check (length(first_message) <= 2000),
  add constraint experiments_assumption_fk foreign key (assumption_id, workspace_id)
    references assumptions (id, workspace_id) on delete set null (assumption_id),
  add constraint experiments_target_fits check (target_successes is null or target_contacts is null or target_successes <= target_contacts);

create table test_contacts (
  id            uuid primary key default gen_random_uuid(),
  workspace_id  uuid not null,
  experiment_id uuid not null,
  label         text not null check (length(label) between 1 and 80),
  channel       text check (length(channel) <= 60),
  stage         text not null default 'contacted' check (stage in ('contacted', 'replied', 'interested', 'paid', 'declined')),
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (id, workspace_id),
  foreign key (experiment_id, workspace_id) references experiments (id, workspace_id) on delete cascade
);
create index test_contacts_experiment on test_contacts (workspace_id, experiment_id);

alter table private_evidence
  add column experiment_id uuid,
  add column contact_id    uuid,
  add constraint private_evidence_experiment_fk foreign key (experiment_id, workspace_id)
    references experiments (id, workspace_id) on delete set null (experiment_id),
  add constraint private_evidence_contact_fk foreign key (contact_id, workspace_id)
    references test_contacts (id, workspace_id) on delete set null (contact_id);
create index private_evidence_experiment on private_evidence (workspace_id, experiment_id) where experiment_id is not null;

-- A decision can close a test; the decision stays if the test is removed.
alter table decisions
  add column experiment_id uuid,
  add constraint decisions_experiment_fk foreign key (experiment_id, workspace_id)
    references experiments (id, workspace_id) on delete set null (experiment_id);
