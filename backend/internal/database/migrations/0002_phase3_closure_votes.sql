CREATE TABLE public.closure_votes (
    agreement_id uuid NOT NULL,
    version_id uuid NOT NULL,
    user_id uuid NOT NULL,
    voted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (agreement_id, version_id, user_id),
    FOREIGN KEY (agreement_id, version_id) REFERENCES public.versions(agreement_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (agreement_id, user_id) REFERENCES public.memberships(agreement_id, user_id) ON DELETE RESTRICT
);
CREATE INDEX closure_votes_agreement_idx ON public.closure_votes(agreement_id, voted_at);
ALTER TABLE public.closure_votes ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.closure_votes FORCE ROW LEVEL SECURITY;
CREATE POLICY closure_votes_member ON public.closure_votes USING (
    EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=closure_votes.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)
) WITH CHECK (
    EXISTS (SELECT 1 FROM public.memberships m WHERE m.agreement_id=closure_votes.agreement_id AND m.user_id=nullif(current_setting('app.user_id',true),'')::uuid)
);
CREATE TRIGGER closure_votes_immutable BEFORE UPDATE OR DELETE ON public.closure_votes FOR EACH ROW EXECUTE FUNCTION public.reject_immutable_row_change();

ALTER TABLE public.evidence ADD COLUMN obligation_id uuid;
ALTER TABLE public.evidence ADD CONSTRAINT evidence_agreement_obligation_fk
    FOREIGN KEY (agreement_id, obligation_id) REFERENCES public.obligations(agreement_id, id) ON DELETE RESTRICT;
CREATE INDEX evidence_obligation_idx ON public.evidence(agreement_id, obligation_id) WHERE obligation_id IS NOT NULL;
