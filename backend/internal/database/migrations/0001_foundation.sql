-- Foundation v1.2 Phase 1 foundation. Business workflows are intentionally not implemented here.
CREATE TABLE public.profiles (
    id uuid PRIMARY KEY,
    display_name text NOT NULL DEFAULT '' CHECK (char_length(display_name) <= 120),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE public.profiles IS 'Application profile projection keyed by the verified Supabase Auth subject. No browser writes.';

DO $$ DECLARE app_role record; BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='promiseledger_app') THEN
    EXECUTE 'CREATE ROLE promiseledger_app NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS';
  END IF;
  SELECT rolsuper,rolbypassrls,rolcreatedb,rolcreaterole,rolcanlogin,rolinherit
    INTO app_role FROM pg_roles WHERE rolname='promiseledger_app';
  IF app_role.rolsuper OR app_role.rolbypassrls OR app_role.rolcreatedb OR app_role.rolcreaterole OR app_role.rolcanlogin OR app_role.rolinherit THEN
    RAISE EXCEPTION 'promiseledger_app exists with unsafe role attributes';
  END IF;
END $$;

CREATE TABLE public.agreements (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_by uuid NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    title text NOT NULL CHECK (char_length(btrim(title)) BETWEEN 1 AND 200),
    currency char(3) NOT NULL DEFAULT 'INR' CHECK (currency = 'INR'),
    state text NOT NULL DEFAULT 'DRAFT' CHECK (state IN ('DRAFT','NEGOTIATING','ACTIVE','COMPLETED','CANCELLED','TERMINATED')),
    active_version_id uuid,
    revision bigint NOT NULL DEFAULT 0 CHECK (revision >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE public.memberships (
    agreement_id uuid NOT NULL REFERENCES public.agreements(id) ON DELETE RESTRICT,
    user_id uuid NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    party text NOT NULL CHECK (party IN ('CLIENT','PROVIDER')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (agreement_id,user_id),
    UNIQUE (agreement_id,party),
    UNIQUE (agreement_id,user_id,party)
);
ALTER TABLE public.agreements
  ADD CONSTRAINT agreements_creator_membership_fk
  FOREIGN KEY (id,created_by) REFERENCES public.memberships(agreement_id,user_id)
  DEFERRABLE INITIALLY DEFERRED;
CREATE INDEX memberships_user_id_idx ON public.memberships(user_id);

CREATE TABLE public.invitations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL REFERENCES public.agreements(id) ON DELETE RESTRICT,
    intended_email text NOT NULL CHECK (char_length(intended_email) BETWEEN 3 AND 320),
    party text NOT NULL CHECK (party IN ('CLIENT','PROVIDER')),
    created_by uuid NOT NULL,
    token_digest bytea NOT NULL UNIQUE CHECK (octet_length(token_digest)=32),
    expires_at timestamptz NOT NULL,
    consumed_at timestamptz,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (agreement_id,id),
    FOREIGN KEY (agreement_id,created_by) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT,
    CHECK (expires_at > created_at),
    CHECK (consumed_at IS NULL OR revoked_at IS NULL)
);
CREATE INDEX invitations_agreement_id_idx ON public.invitations(agreement_id);
CREATE UNIQUE INDEX invitations_one_open_slot_idx ON public.invitations(agreement_id,party) WHERE consumed_at IS NULL AND revoked_at IS NULL;

CREATE TABLE public.versions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL REFERENCES public.agreements(id) ON DELETE RESTRICT,
    version_no integer NOT NULL CHECK (version_no > 0),
    parent_id uuid,
    change_type text NOT NULL CHECK (change_type IN ('INITIAL','AMENDMENT')),
    state text NOT NULL DEFAULT 'DRAFT' CHECK (state IN ('DRAFT','PROPOSED','ACTIVE','SUPERSEDED','REJECTED','WITHDRAWN')),
    canonical_schema_version smallint NOT NULL DEFAULT 1 CHECK (canonical_schema_version > 0),
    canonical_json jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(canonical_json)='object'),
    content_hash bytea CHECK (content_hash IS NULL OR octet_length(content_hash)=32),
    author_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    proposed_at timestamptz,
    UNIQUE (agreement_id,version_no),
    UNIQUE (agreement_id,id),
    UNIQUE (agreement_id,id,content_hash),
    FOREIGN KEY (agreement_id,parent_id) REFERENCES public.versions(agreement_id,id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,author_id) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT,
    CHECK ((state='DRAFT' AND proposed_at IS NULL) OR (state<>'DRAFT' AND proposed_at IS NOT NULL)),
    CHECK ((state='DRAFT' AND content_hash IS NULL) OR (state<>'DRAFT' AND content_hash IS NOT NULL))
);
CREATE FUNCTION public.prevent_proposed_version_rewrite() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.state <> 'DRAFT' AND ROW(NEW.agreement_id,NEW.version_no,NEW.parent_id,NEW.change_type,NEW.canonical_schema_version,NEW.canonical_json,NEW.content_hash,NEW.author_id,NEW.created_at,NEW.proposed_at)
     IS DISTINCT FROM ROW(OLD.agreement_id,OLD.version_no,OLD.parent_id,OLD.change_type,OLD.canonical_schema_version,OLD.canonical_json,OLD.content_hash,OLD.author_id,OLD.created_at,OLD.proposed_at) THEN
    RAISE EXCEPTION 'proposed agreement version content is immutable' USING ERRCODE='23514';
  END IF;
  IF NEW.state IS DISTINCT FROM OLD.state AND NOT (
      (OLD.state='DRAFT' AND NEW.state IN ('PROPOSED','REJECTED','WITHDRAWN')) OR
      (OLD.state='PROPOSED' AND NEW.state IN ('ACTIVE','REJECTED','WITHDRAWN')) OR
      (OLD.state='ACTIVE' AND NEW.state='SUPERSEDED')) THEN
    RAISE EXCEPTION 'invalid agreement version state transition' USING ERRCODE='23514';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER versions_immutable_after_proposal BEFORE UPDATE ON public.versions FOR EACH ROW EXECUTE FUNCTION public.prevent_proposed_version_rewrite();
CREATE UNIQUE INDEX versions_one_active_per_agreement_idx ON public.versions(agreement_id) WHERE state='ACTIVE';
CREATE UNIQUE INDEX versions_one_open_amendment_idx ON public.versions(agreement_id) WHERE change_type='AMENDMENT' AND state IN ('DRAFT','PROPOSED');
ALTER TABLE public.agreements ADD CONSTRAINT agreements_active_version_fk FOREIGN KEY (id,active_version_id) REFERENCES public.versions(agreement_id,id) DEFERRABLE INITIALLY DEFERRED;
CREATE FUNCTION public.check_active_version_pointer() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE active_id uuid; active_state text;
BEGIN
  SELECT active_version_id INTO active_id FROM public.agreements WHERE id=NEW.agreement_id;
  IF NEW.state='ACTIVE' AND active_id IS DISTINCT FROM NEW.id THEN RAISE EXCEPTION 'active version pointer mismatch' USING ERRCODE='23514'; END IF;
  IF active_id=NEW.id AND NEW.state<>'ACTIVE' THEN RAISE EXCEPTION 'active version pointer must reference an active version' USING ERRCODE='23514'; END IF;
  RETURN NEW;
END $$;
CREATE CONSTRAINT TRIGGER versions_active_pointer_consistent AFTER INSERT OR UPDATE ON public.versions DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_active_version_pointer();
CREATE FUNCTION public.check_agreement_active_pointer() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE version_state text;
BEGIN
  IF NEW.active_version_id IS NULL THEN RETURN NEW; END IF;
  SELECT state INTO version_state FROM public.versions WHERE agreement_id=NEW.id AND id=NEW.active_version_id;
  IF version_state IS DISTINCT FROM 'ACTIVE' THEN RAISE EXCEPTION 'agreement active version pointer must reference an active version' USING ERRCODE='23514'; END IF;
  RETURN NEW;
END $$;
CREATE CONSTRAINT TRIGGER agreements_active_pointer_consistent AFTER INSERT OR UPDATE ON public.agreements DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_agreement_active_pointer();

CREATE TABLE public.terms (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL,
    version_id uuid NOT NULL,
    stable_term_key text NOT NULL CHECK (char_length(stable_term_key) BETWEEN 1 AND 120),
    description text NOT NULL CHECK (char_length(description) BETWEEN 1 AND 4000),
    acceptance_criteria jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(acceptance_criteria)='array'),
    due_at timestamptz,
    review_days integer NOT NULL DEFAULT 0 CHECK (review_days BETWEEN 0 AND 365),
    payment_due_days integer NOT NULL DEFAULT 0 CHECK (payment_due_days BETWEEN 0 AND 365),
    amount_minor bigint NOT NULL CHECK (amount_minor BETWEEN 0 AND 9007199254740991),
    currency char(3) NOT NULL DEFAULT 'INR' CHECK (currency='INR'),
    UNIQUE (agreement_id,id),
    UNIQUE (version_id,stable_term_key),
    UNIQUE (agreement_id,id,stable_term_key),
    FOREIGN KEY (agreement_id,version_id) REFERENCES public.versions(agreement_id,id) ON DELETE RESTRICT
);
CREATE INDEX terms_due_at_idx ON public.terms(due_at);
CREATE FUNCTION public.guard_term_write() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE old_version_state text; new_version_state text;
BEGIN
  IF TG_OP='INSERT' THEN
    SELECT state INTO new_version_state FROM public.versions WHERE agreement_id=NEW.agreement_id AND id=NEW.version_id;
    IF new_version_state IS DISTINCT FROM 'DRAFT' THEN RAISE EXCEPTION 'terms may only be added to a draft version'; END IF;
    RETURN NEW;
  ELSIF TG_OP='DELETE' THEN
    SELECT state INTO old_version_state FROM public.versions WHERE agreement_id=OLD.agreement_id AND id=OLD.version_id;
    IF old_version_state IS DISTINCT FROM 'DRAFT' THEN RAISE EXCEPTION 'terms in a proposed version are immutable'; END IF;
    RETURN OLD;
  END IF;
  SELECT state INTO old_version_state FROM public.versions WHERE agreement_id=OLD.agreement_id AND id=OLD.version_id;
  SELECT state INTO new_version_state FROM public.versions WHERE agreement_id=NEW.agreement_id AND id=NEW.version_id;
  IF old_version_state IS DISTINCT FROM 'DRAFT' OR new_version_state IS DISTINCT FROM 'DRAFT' THEN
    RAISE EXCEPTION 'terms in a proposed version are immutable';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER terms_draft_only BEFORE INSERT OR UPDATE OR DELETE ON public.terms FOR EACH ROW EXECUTE FUNCTION public.guard_term_write();

CREATE TABLE public.approvals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL,
    version_id uuid NOT NULL,
    user_id uuid NOT NULL,
    content_hash bytea NOT NULL CHECK (octet_length(content_hash)=32),
    approved_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (version_id,user_id),
    FOREIGN KEY (agreement_id,version_id,content_hash) REFERENCES public.versions(agreement_id,id,content_hash) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,user_id) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT
);

CREATE TABLE public.obligations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL REFERENCES public.agreements(id) ON DELETE RESTRICT,
    term_id uuid NOT NULL,
    stable_term_key text NOT NULL,
    instance_no integer NOT NULL DEFAULT 1 CHECK (instance_no > 0),
    state text NOT NULL DEFAULT 'PENDING' CHECK (state IN ('PENDING','SUBMITTED','ACCEPTED','REVISION_REQUESTED','SUPERSEDED')),
    accepted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (agreement_id,id),
    UNIQUE (agreement_id,stable_term_key,instance_no),
    FOREIGN KEY (agreement_id,term_id,stable_term_key) REFERENCES public.terms(agreement_id,id,stable_term_key) ON DELETE RESTRICT
);
CREATE UNIQUE INDEX obligations_one_active_term_idx ON public.obligations(agreement_id,stable_term_key) WHERE state<>'SUPERSEDED';
CREATE INDEX obligations_agreement_state_idx ON public.obligations(agreement_id,state);

CREATE TABLE public.submissions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL,
    obligation_id uuid NOT NULL,
    author_id uuid NOT NULL,
    revision_no integer NOT NULL CHECK (revision_no > 0),
    note text NOT NULL DEFAULT '' CHECK (char_length(note)<=4000),
    submitted_at timestamptz NOT NULL DEFAULT now(),
    decision text CHECK (decision IS NULL OR decision IN ('ACCEPTED','REVISION_REQUESTED')),
    reviewed_by uuid,
    reviewed_at timestamptz,
    reason text,
    UNIQUE (obligation_id,revision_no),
    UNIQUE (agreement_id,id),
    FOREIGN KEY (agreement_id,obligation_id) REFERENCES public.obligations(agreement_id,id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,author_id) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,reviewed_by) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT
);

CREATE TABLE public.evidence (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL,
    submission_id uuid,
    private_object_key text NOT NULL UNIQUE CHECK (private_object_key !~ '(^/|\.\.|^https?://)'),
    original_filename text NOT NULL CHECK (char_length(original_filename) BETWEEN 1 AND 255),
    sha256 bytea NOT NULL CHECK (octet_length(sha256)=32),
    size_bytes bigint NOT NULL CHECK (size_bytes BETWEEN 1 AND 10485760),
    media_type text NOT NULL CHECK (char_length(media_type)<=255),
    uploaded_by uuid NOT NULL,
    uploaded_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (agreement_id,id),
    FOREIGN KEY (agreement_id,submission_id) REFERENCES public.submissions(agreement_id,id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,uploaded_by) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT
);

CREATE TABLE public.payments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL,
    obligation_id uuid NOT NULL,
    reported_by uuid NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor BETWEEN 1 AND 9007199254740991),
    currency char(3) NOT NULL CHECK (currency='INR'),
    reference text NOT NULL DEFAULT '' CHECK (char_length(reference)<=500),
    state text NOT NULL DEFAULT 'REPORTED' CHECK (state IN ('PENDING_CORRECTION_APPROVAL','REPORTED','CONFIRMED','DISPUTED')),
    confirmed_by uuid,
    confirmed_at timestamptz,
    disputed_by uuid,
    disputed_at timestamptz,
    replacement_of_payment_id uuid,
    correction_request_hash bytea CHECK (correction_request_hash IS NULL OR octet_length(correction_request_hash)=32),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (agreement_id,id),
    FOREIGN KEY (agreement_id,obligation_id) REFERENCES public.obligations(agreement_id,id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,reported_by) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,confirmed_by) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,disputed_by) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,replacement_of_payment_id) REFERENCES public.payments(agreement_id,id) ON DELETE RESTRICT,
    CHECK (
      (state='CONFIRMED' AND confirmed_by IS NOT NULL AND confirmed_at IS NOT NULL AND disputed_by IS NULL AND disputed_at IS NULL) OR
      (state='DISPUTED' AND disputed_by IS NOT NULL AND disputed_at IS NOT NULL AND confirmed_by IS NULL AND confirmed_at IS NULL) OR
      (state IN ('PENDING_CORRECTION_APPROVAL','REPORTED') AND confirmed_by IS NULL AND confirmed_at IS NULL AND disputed_by IS NULL AND disputed_at IS NULL)
    ),
    CHECK (state<>'PENDING_CORRECTION_APPROVAL' OR (replacement_of_payment_id IS NOT NULL AND correction_request_hash IS NOT NULL))
);
CREATE INDEX payments_obligation_state_idx ON public.payments(obligation_id,state);
CREATE UNIQUE INDEX payments_one_pending_replacement_idx ON public.payments(agreement_id,replacement_of_payment_id) WHERE state='PENDING_CORRECTION_APPROVAL';

CREATE FUNCTION public.reject_immutable_row_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'historical records are immutable';
END $$;

CREATE FUNCTION public.agreement_member_party(target_agreement_id uuid,target_user_id uuid) RETURNS text
LANGUAGE sql STABLE SECURITY DEFINER SET search_path=pg_catalog,public AS $$
  SELECT party FROM public.memberships WHERE agreement_id=target_agreement_id AND user_id=target_user_id
$$;
REVOKE ALL ON FUNCTION public.agreement_member_party(uuid,uuid) FROM PUBLIC;

CREATE TABLE public.correction_approvals (
    agreement_id uuid NOT NULL,
    payment_id uuid NOT NULL,
    user_id uuid NOT NULL,
    request_hash bytea NOT NULL CHECK (octet_length(request_hash)=32),
    approved_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (payment_id,user_id),
    FOREIGN KEY (agreement_id,payment_id) REFERENCES public.payments(agreement_id,id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,user_id) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT
);

CREATE FUNCTION public.validate_correction_approval() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public AS $$
DECLARE correction_state text; expected_hash bytea;
BEGIN
  SELECT state,correction_request_hash INTO correction_state,expected_hash
    FROM public.payments WHERE agreement_id=NEW.agreement_id AND id=NEW.payment_id FOR UPDATE;
  IF correction_state IS DISTINCT FROM 'PENDING_CORRECTION_APPROVAL' OR expected_hash IS DISTINCT FROM NEW.request_hash THEN
    RAISE EXCEPTION 'correction approval does not match an open correction request';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER correction_approvals_validate BEFORE INSERT ON public.correction_approvals FOR EACH ROW EXECUTE FUNCTION public.validate_correction_approval();
CREATE TRIGGER correction_approvals_no_rewrite BEFORE UPDATE OR DELETE ON public.correction_approvals FOR EACH ROW EXECUTE FUNCTION public.reject_immutable_row_change();

CREATE FUNCTION public.guard_payment_write() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public AS $$
DECLARE reported_party text; confirmation_party text; dispute_party text; original_state text; original_obligation uuid;
DECLARE obligation_amount bigint; obligation_currency char(3); confirmed_total bigint; approved_parties integer;
BEGIN
  IF TG_OP='DELETE' THEN RAISE EXCEPTION 'payment history cannot be deleted'; END IF;
  IF TG_OP='UPDATE' THEN
    IF OLD.state IN ('CONFIRMED','DISPUTED') THEN RAISE EXCEPTION 'confirmed and disputed payment records are immutable'; END IF;
    IF ROW(NEW.id,NEW.agreement_id,NEW.obligation_id,NEW.reported_by,NEW.amount_minor,NEW.currency,NEW.reference,NEW.replacement_of_payment_id,NEW.correction_request_hash,NEW.created_at)
       IS DISTINCT FROM ROW(OLD.id,OLD.agreement_id,OLD.obligation_id,OLD.reported_by,OLD.amount_minor,OLD.currency,OLD.reference,OLD.replacement_of_payment_id,OLD.correction_request_hash,OLD.created_at) THEN
      RAISE EXCEPTION 'reported payment details are immutable';
    END IF;
    IF NOT ((OLD.state='REPORTED' AND NEW.state IN ('CONFIRMED','DISPUTED')) OR (OLD.state='PENDING_CORRECTION_APPROVAL' AND NEW.state='REPORTED')) THEN
      RAISE EXCEPTION 'invalid payment state transition';
    END IF;
    IF OLD.state='PENDING_CORRECTION_APPROVAL' AND NEW.state='REPORTED' THEN
      SELECT count(DISTINCT m.party) INTO approved_parties
        FROM public.correction_approvals ca JOIN public.memberships m ON m.agreement_id=ca.agreement_id AND m.user_id=ca.user_id
        WHERE ca.agreement_id=NEW.agreement_id AND ca.payment_id=NEW.id AND ca.request_hash=OLD.correction_request_hash;
      IF approved_parties<>2 THEN RAISE EXCEPTION 'both parties must approve the correction before reporting'; END IF;
    END IF;
  ELSIF TG_OP='INSERT' THEN
    IF NEW.state NOT IN ('REPORTED','PENDING_CORRECTION_APPROVAL') THEN RAISE EXCEPTION 'payment cannot be inserted in a final state'; END IF;
  END IF;

  SELECT public.agreement_member_party(NEW.agreement_id,NEW.reported_by) INTO reported_party;
  IF NEW.replacement_of_payment_id IS NULL AND reported_party IS DISTINCT FROM 'CLIENT' THEN
    RAISE EXCEPTION 'only the client may report a payment';
  END IF;
  IF NEW.replacement_of_payment_id IS NOT NULL AND reported_party IS NULL THEN
    RAISE EXCEPTION 'a correction requester must be an agreement member';
  END IF;
  IF NEW.replacement_of_payment_id IS NOT NULL THEN
    IF NEW.correction_request_hash IS NULL OR (TG_OP='INSERT' AND NEW.state<>'PENDING_CORRECTION_APPROVAL') THEN
      RAISE EXCEPTION 'a replacement must be created as a mutually approved correction request';
    END IF;
    SELECT state,obligation_id INTO original_state,original_obligation FROM public.payments
      WHERE agreement_id=NEW.agreement_id AND id=NEW.replacement_of_payment_id;
    IF original_state IS DISTINCT FROM 'DISPUTED' OR original_obligation IS DISTINCT FROM NEW.obligation_id THEN
      RAISE EXCEPTION 'a replacement must reference a disputed payment for the same obligation';
    END IF;
  ELSIF NEW.correction_request_hash IS NOT NULL THEN
    RAISE EXCEPTION 'correction hash requires a replacement payment';
  END IF;

  PERFORM pg_advisory_xact_lock(hashtextextended(NEW.agreement_id::text || ':' || NEW.obligation_id::text,0));
  SELECT t.amount_minor,t.currency INTO obligation_amount,obligation_currency
    FROM public.obligations o JOIN public.terms t ON t.agreement_id=o.agreement_id AND t.id=o.term_id
    WHERE o.agreement_id=NEW.agreement_id AND o.id=NEW.obligation_id;
  IF obligation_amount IS NULL OR NEW.currency IS DISTINCT FROM obligation_currency THEN
    RAISE EXCEPTION 'payment currency does not match the approved obligation';
  END IF;
  IF NEW.state='CONFIRMED' THEN
    SELECT coalesce(sum(p.amount_minor),0) INTO confirmed_total FROM public.payments p
      WHERE p.agreement_id=NEW.agreement_id AND p.obligation_id=NEW.obligation_id AND p.state='CONFIRMED' AND p.id<>NEW.id;
    SELECT public.agreement_member_party(NEW.agreement_id,NEW.confirmed_by) INTO confirmation_party;
    IF confirmation_party IS DISTINCT FROM 'PROVIDER' THEN RAISE EXCEPTION 'only the provider may confirm a payment'; END IF;
    IF confirmed_total + NEW.amount_minor > obligation_amount THEN RAISE EXCEPTION 'confirmed payments exceed the approved obligation amount'; END IF;
  END IF;
  IF NEW.state='DISPUTED' THEN
    SELECT public.agreement_member_party(NEW.agreement_id,NEW.disputed_by) INTO dispute_party;
    IF dispute_party IS DISTINCT FROM 'PROVIDER' THEN RAISE EXCEPTION 'only the provider may dispute a reported payment'; END IF;
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER payments_guard BEFORE INSERT OR UPDATE OR DELETE ON public.payments FOR EACH ROW EXECUTE FUNCTION public.guard_payment_write();

CREATE TABLE public.documents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL REFERENCES public.agreements(id) ON DELETE RESTRICT,
    object_key text NOT NULL UNIQUE CHECK (object_key !~ '(^/|\.\.|^https?://)'),
    original_filename text NOT NULL CHECK (char_length(original_filename) BETWEEN 1 AND 255),
    media_type text NOT NULL CHECK (char_length(media_type)<=255),
    size_bytes bigint NOT NULL CHECK (size_bytes BETWEEN 1 AND 10485760),
    sha256 bytea NOT NULL CHECK (octet_length(sha256)=32),
    parser_status text NOT NULL DEFAULT 'PENDING' CHECK (parser_status IN ('PENDING','READY','FAILED')),
    uploaded_by uuid NOT NULL,
    uploaded_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (agreement_id,id),
    FOREIGN KEY (agreement_id,uploaded_by) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT
);

CREATE TABLE public.disputes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id uuid NOT NULL REFERENCES public.agreements(id) ON DELETE RESTRICT,
    related_record_type text NOT NULL CHECK (related_record_type IN ('PAYMENT','OBLIGATION','SUBMISSION')),
    payment_id uuid,
    obligation_id uuid,
    submission_id uuid,
    opened_by uuid NOT NULL,
    reason text NOT NULL CHECK (char_length(reason) BETWEEN 1 AND 4000),
    status text NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN','RESOLVED')),
    resolution text CHECK (resolution IS NULL OR char_length(resolution)<=4000),
    created_at timestamptz NOT NULL DEFAULT now(),
    resolved_at timestamptz,
    UNIQUE (agreement_id,id),
    FOREIGN KEY (agreement_id,opened_by) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,payment_id) REFERENCES public.payments(agreement_id,id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,obligation_id) REFERENCES public.obligations(agreement_id,id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id,submission_id) REFERENCES public.submissions(agreement_id,id) ON DELETE RESTRICT,
    CHECK (num_nonnulls(payment_id,obligation_id,submission_id)=1),
    CHECK ((related_record_type='PAYMENT' AND payment_id IS NOT NULL) OR (related_record_type='OBLIGATION' AND obligation_id IS NOT NULL) OR (related_record_type='SUBMISSION' AND submission_id IS NOT NULL)),
    CHECK ((status='OPEN' AND resolved_at IS NULL) OR (status='RESOLVED' AND resolved_at IS NOT NULL))
);

CREATE TABLE public.audit_events (
    agreement_id uuid NOT NULL REFERENCES public.agreements(id) ON DELETE RESTRICT,
    sequence_no bigint NOT NULL CHECK (sequence_no > 0),
    actor_id uuid NOT NULL,
    action text NOT NULL CHECK (char_length(action) BETWEEN 1 AND 120),
    entity_type text NOT NULL CHECK (char_length(entity_type)<=80),
    entity_id uuid,
    request_id text NOT NULL CHECK (char_length(request_id)<=80),
    payload_schema_version smallint NOT NULL DEFAULT 1 CHECK (payload_schema_version>0),
    metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(metadata_json)='object'),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    prev_hash bytea CHECK (prev_hash IS NULL OR octet_length(prev_hash)=32),
    event_hash bytea NOT NULL CHECK (octet_length(event_hash)=32),
    PRIMARY KEY (agreement_id,sequence_no),
    FOREIGN KEY (agreement_id,actor_id) REFERENCES public.memberships(agreement_id,user_id) ON DELETE RESTRICT
);

CREATE TABLE public.idempotency_keys (
    actor_id uuid NOT NULL,
    operation text NOT NULL CHECK (char_length(operation) BETWEEN 1 AND 120),
    key text NOT NULL CHECK (char_length(key) BETWEEN 8 AND 200),
    request_fingerprint bytea NOT NULL CHECK (octet_length(request_fingerprint)=32),
    sanitized_response_metadata jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(sanitized_response_metadata)='object'),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL DEFAULT now()+interval '24 hours',
    PRIMARY KEY (actor_id,operation,key),
    FOREIGN KEY (actor_id) REFERENCES public.profiles(id) ON DELETE RESTRICT,
    CHECK (expires_at > created_at AND expires_at <= created_at+interval '24 hours')
);
CREATE INDEX idempotency_expiry_idx ON public.idempotency_keys(expires_at);

-- Browser roles receive no direct domain table access. The Go API must enforce membership
-- and role authorization on every operation. Set app.user_id within each transaction for RLS.
DO $$ DECLARE t text; BEGIN
  FOREACH t IN ARRAY ARRAY['profiles','agreements','memberships','invitations','versions','terms','approvals','obligations','submissions','evidence','payments','correction_approvals','documents','disputes','audit_events','idempotency_keys'] LOOP
    EXECUTE format('ALTER TABLE public.%I ENABLE ROW LEVEL SECURITY',t);
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname='anon') THEN EXECUTE format('REVOKE ALL ON public.%I FROM anon',t); END IF;
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname='authenticated') THEN EXECUTE format('REVOKE ALL ON public.%I FROM authenticated',t); END IF;
  END LOOP;
END $$;

GRANT USAGE ON SCHEMA public TO promiseledger_app;
GRANT SELECT,INSERT,UPDATE ON public.profiles,public.agreements,public.memberships,public.invitations,public.versions,public.terms,public.approvals,public.obligations,public.submissions,public.evidence,public.payments,public.correction_approvals,public.documents,public.disputes,public.idempotency_keys TO promiseledger_app;
GRANT DELETE ON public.idempotency_keys TO promiseledger_app;
GRANT SELECT,INSERT ON public.audit_events TO promiseledger_app;
GRANT EXECUTE ON FUNCTION public.agreement_member_party(uuid,uuid) TO promiseledger_app;
REVOKE UPDATE,DELETE ON public.audit_events FROM promiseledger_app;
REVOKE UPDATE,DELETE ON public.approvals,public.correction_approvals FROM promiseledger_app;

CREATE FUNCTION public.actor_is_agreement_member(target_agreement_id uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path=pg_catalog,public AS $$
  SELECT EXISTS (
    SELECT 1 FROM public.memberships m
    WHERE m.agreement_id=target_agreement_id
      AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid
  )
$$;
REVOKE ALL ON FUNCTION public.actor_is_agreement_member(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.actor_is_agreement_member(uuid) TO promiseledger_app;

CREATE POLICY profiles_self ON public.profiles USING (id = nullif(current_setting('app.user_id',true),'')::uuid) WITH CHECK (id = nullif(current_setting('app.user_id',true),'')::uuid);
CREATE POLICY agreements_member_or_creator ON public.agreements USING (created_by=nullif(current_setting('app.user_id',true),'')::uuid OR EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=agreements.id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (created_by=nullif(current_setting('app.user_id',true),'')::uuid OR EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=agreements.id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY memberships_select_agreement ON public.memberships FOR SELECT USING (
  user_id=nullif(current_setting('app.user_id',true),'')::uuid OR
  ((current_user='promiseledger_app' OR pg_has_role(current_user,'promiseledger_app','member')) AND public.actor_is_agreement_member(agreement_id))
);
-- Membership insert is restricted to the trusted backend DB role; invitation/creator
-- validation must be enforced in the Go service before this statement is issued.
CREATE POLICY memberships_insert_backend ON public.memberships FOR INSERT WITH CHECK (true);
CREATE POLICY invitations_member ON public.invitations USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=invitations.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=invitations.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY versions_member ON public.versions USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=versions.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=versions.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY terms_member ON public.terms USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=terms.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=terms.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY approvals_member ON public.approvals USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=approvals.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=approvals.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY obligations_member ON public.obligations USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=obligations.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=obligations.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY submissions_member ON public.submissions USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=submissions.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=submissions.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY evidence_member ON public.evidence USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=evidence.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=evidence.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY payments_member ON public.payments USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=payments.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=payments.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY correction_approvals_member ON public.correction_approvals USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=correction_approvals.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=correction_approvals.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY documents_member ON public.documents USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=documents.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=documents.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY disputes_member ON public.disputes USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=disputes.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=disputes.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY audit_member ON public.audit_events USING (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=audit_events.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)) WITH CHECK (EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=audit_events.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid));
CREATE POLICY idempotency_owner ON public.idempotency_keys USING (actor_id=nullif(current_setting('app.user_id',true),'')::uuid) WITH CHECK (actor_id=nullif(current_setting('app.user_id',true),'')::uuid);

COMMENT ON TABLE public.audit_events IS 'Append-only hash chain; tamper-evident only relative to trusted external checkpoints.';
COMMENT ON TABLE public.idempotency_keys IS '24-hour retry window; never store credentials, raw bodies or private AI content.';
