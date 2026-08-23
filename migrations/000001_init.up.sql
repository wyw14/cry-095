CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE users (
  id text PRIMARY KEY,
  email text NOT NULL UNIQUE,
  display_name text NOT NULL,
  password_hash text NOT NULL,
  roles text[] NOT NULL DEFAULT '{}',
  refresh_revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE bands (
  id text PRIMARY KEY,
  owner_id text GENERATED ALWAYS AS (payload->>'OwnerID') STORED REFERENCES users(id),
  version bigint NOT NULL CHECK(version > 0),
  payload jsonb NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE venues (
  id text PRIMARY KEY,
  owner_id text GENERATED ALWAYS AS (payload->'Owner'->>'OwnerID') STORED REFERENCES users(id),
  capacity integer GENERATED ALWAYS AS ((payload->>'Capacity')::integer) STORED CHECK(capacity > 0),
  version bigint NOT NULL CHECK(version > 0),
  payload jsonb NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE show_requests (
  id text PRIMARY KEY,
  venue_id text GENERATED ALWAYS AS (payload->>'VenueID') STORED REFERENCES venues(id),
  organizer_id text GENERATED ALWAYS AS (payload->>'OrganizerID') STORED REFERENCES users(id),
  status text GENERATED ALWAYS AS (payload->>'Status') STORED CHECK(status IN ('draft','published','reviewing','closed','cancelled')),
  apply_by text GENERATED ALWAYS AS (payload->>'ApplyBy') STORED,
  version bigint NOT NULL CHECK(version > 0),
  payload jsonb NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX show_requests_search_idx ON show_requests(status, apply_by DESC, id);

CREATE TABLE applications (
  id text PRIMARY KEY,
  request_id text GENERATED ALWAYS AS (payload->>'RequestID') STORED REFERENCES show_requests(id),
  band_id text GENERATED ALWAYS AS (payload->>'BandID') STORED REFERENCES bands(id),
  venue_id text GENERATED ALWAYS AS (payload->>'VenueID') STORED REFERENCES venues(id),
  direction text GENERATED ALWAYS AS (payload->>'Direction') STORED CHECK(direction IN ('band_applies','venue_invites')),
  status text GENERATED ALWAYS AS (payload->>'Status') STORED CHECK(status IN ('submitted','shortlisted','declined','withdrawn','intent_confirmed')),
  version bigint NOT NULL CHECK(version > 0),
  payload jsonb NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(request_id, band_id, direction)
);
CREATE INDEX applications_candidate_idx ON applications(request_id,status,updated_at DESC);

CREATE TABLE agreements (
  id text PRIMARY KEY,
  request_id text GENERATED ALWAYS AS (payload->>'RequestID') STORED REFERENCES show_requests(id),
  venue_id text GENERATED ALWAYS AS (payload->>'VenueID') STORED REFERENCES venues(id),
  band_id text GENERATED ALWAYS AS (payload->>'BandID') STORED REFERENCES bands(id),
  status text GENERATED ALWAYS AS (payload->>'Status') STORED CHECK(status IN ('proposed','negotiating','confirmed','signed','cancelled','completed')),
  version bigint NOT NULL CHECK(version > 0),
  payload jsonb NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX agreements_parties_idx ON agreements(band_id,venue_id,status);

CREATE TABLE schedule_locks (
  id text PRIMARY KEY,
  agreement_id text NOT NULL UNIQUE REFERENCES agreements(id),
  venue_id text NOT NULL REFERENCES venues(id),
  band_id text NOT NULL REFERENCES bands(id),
  starts_at timestamptz NOT NULL,
  ends_at timestamptz NOT NULL CHECK(ends_at > starts_at),
  agreement_version bigint NOT NULL CHECK(agreement_version > 0),
  state text NOT NULL CHECK(state IN ('active','released','fulfilled')),
  version bigint NOT NULL CHECK(version > 0),
  payload jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE schedule_locks ADD CONSTRAINT no_venue_overlap EXCLUDE USING gist (venue_id WITH =, tstzrange(starts_at,ends_at,'[)') WITH &&) WHERE (state='active');
ALTER TABLE schedule_locks ADD CONSTRAINT no_band_overlap EXCLUDE USING gist (band_id WITH =, tstzrange(starts_at,ends_at,'[)') WITH &&) WHERE (state='active');

CREATE TABLE performances (
  id text PRIMARY KEY,
  agreement_id text GENERATED ALWAYS AS (payload->>'AgreementID') STORED UNIQUE REFERENCES agreements(id),
  state text GENERATED ALWAYS AS (payload->>'State') STORED CHECK(state IN ('preparing','checked_in','performed','fee_confirmed','disputed','settled','cancelled')),
  version bigint NOT NULL CHECK(version > 0),
  payload jsonb NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE reviews (
  id text PRIMARY KEY,
  performance_id text NOT NULL REFERENCES performances(id),
  author_id text NOT NULL REFERENCES users(id),
  subject_id text NOT NULL REFERENCES users(id),
  rating integer NOT NULL CHECK(rating BETWEEN 1 AND 5),
  payload jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(performance_id,author_id),
  CHECK(author_id <> subject_id)
);
CREATE TABLE reputations(subject_id text PRIMARY KEY REFERENCES users(id),score integer NOT NULL CHECK(score BETWEEN 0 AND 100),payload jsonb NOT NULL,updated_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE reports(id text PRIMARY KEY,version bigint NOT NULL CHECK(version>0),payload jsonb NOT NULL,updated_at timestamptz NOT NULL DEFAULT now());

CREATE TABLE refresh_tokens(id text PRIMARY KEY,user_id text NOT NULL REFERENCES users(id),token_digest text NOT NULL UNIQUE,expires_at timestamptz NOT NULL,revoked_at timestamptz,created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens(user_id,expires_at DESC);
CREATE TABLE idempotency_keys(scope text NOT NULL,key text NOT NULL,request_hash text NOT NULL,status integer,response bytea,expires_at timestamptz NOT NULL,PRIMARY KEY(scope,key));

CREATE TABLE audit_events(id text PRIMARY KEY,actor_id text NOT NULL,source text NOT NULL,action text NOT NULL,resource_type text NOT NULL,resource_id text NOT NULL,before_data jsonb,after_data jsonb,reason text NOT NULL,request_id text NOT NULL,created_at timestamptz NOT NULL);
CREATE INDEX audit_resource_idx ON audit_events(resource_type,resource_id,created_at DESC);
CREATE FUNCTION reject_audit_mutation() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'audit events are immutable'; END $$;
CREATE TRIGGER audit_no_update_delete BEFORE UPDATE OR DELETE ON audit_events FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();

CREATE TABLE outbox_messages(id bigserial PRIMARY KEY,topic text NOT NULL,payload jsonb NOT NULL,attempts integer NOT NULL DEFAULT 0,available_at timestamptz NOT NULL,status text NOT NULL DEFAULT 'pending',last_error text,created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX outbox_claim_idx ON outbox_messages(status,available_at,id);
CREATE TABLE dead_letters(id bigint PRIMARY KEY,topic text NOT NULL,payload jsonb NOT NULL,attempts integer NOT NULL,error text NOT NULL,failed_at timestamptz NOT NULL);
