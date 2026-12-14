-- The invitee is not a member yet. Lock in the same order as invite creation,
-- and return identifiers only for a matching, usable invitation.
CREATE FUNCTION public.lock_invitation_for_redemption(digest bytea, confirmed_email text)
RETURNS TABLE(outcome text, agreement_id uuid, invitation_id uuid, party text)
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE
    target uuid;
    invitation public.invitations%ROWTYPE;
    agreement public.agreements%ROWTYPE;
    actor uuid := nullif(current_setting('app.user_id',true),'')::uuid;
BEGIN
    IF actor IS NULL OR confirmed_email IS NULL OR confirmed_email = '' THEN
        RETURN QUERY SELECT 'forbidden'::text, NULL::uuid, NULL::uuid, NULL::text;
        RETURN;
    END IF;
    SELECT i.agreement_id INTO target FROM public.invitations i WHERE i.token_digest=digest;
    IF NOT FOUND THEN
        RETURN QUERY SELECT 'missing'::text, NULL::uuid, NULL::uuid, NULL::text;
        RETURN;
    END IF;
    SELECT a.* INTO STRICT agreement FROM public.agreements a WHERE a.id=target FOR UPDATE;
    SELECT i.* INTO STRICT invitation FROM public.invitations i WHERE i.token_digest=digest FOR UPDATE;
    IF agreement.created_by=actor OR lower(invitation.intended_email) <> lower(confirmed_email) THEN
        RETURN QUERY SELECT 'forbidden'::text, NULL::uuid, NULL::uuid, NULL::text;
    ELSIF agreement.state NOT IN ('DRAFT','NEGOTIATING') OR invitation.consumed_at IS NOT NULL
        OR invitation.revoked_at IS NOT NULL OR invitation.expires_at <= clock_timestamp()
        OR EXISTS (SELECT FROM public.memberships m WHERE m.agreement_id=target AND (m.user_id=actor OR m.party=invitation.party)) THEN
        RETURN QUERY SELECT 'closed'::text, NULL::uuid, NULL::uuid, NULL::text;
    ELSE
        RETURN QUERY SELECT 'ready'::text, target, invitation.id, invitation.party::text;
    END IF;
END $$;

-- Keep the membership lock used for consent and artifact persistence without
-- granting UPDATE on memberships to the runtime login.
CREATE FUNCTION public.lock_agreement_membership(target uuid, lock_both boolean) RETURNS boolean
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE
    actor uuid := nullif(current_setting('app.user_id',true),'')::uuid;
BEGIN
    PERFORM 1 FROM public.memberships m
    WHERE m.agreement_id=target AND (m.user_id=actor OR lock_both)
      AND EXISTS (SELECT FROM public.memberships a WHERE a.agreement_id=target AND a.user_id=actor)
    ORDER BY m.user_id
    FOR KEY SHARE;
    RETURN FOUND AND EXISTS (SELECT FROM public.memberships m WHERE m.agreement_id=target AND m.user_id=actor);
END $$;

-- Reports expose only the participant labels already visible in that report.
CREATE FUNCTION public.report_participants(target uuid) RETURNS TABLE(party text, display_name text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path=pg_catalog AS $$
    SELECT m.party,p.display_name FROM public.memberships m JOIN public.profiles p ON p.id=m.user_id
    WHERE m.agreement_id=target AND public.actor_is_agreement_member(target)
$$;

REVOKE ALL ON FUNCTION public.lock_invitation_for_redemption(bytea,text),public.lock_agreement_membership(uuid,boolean),public.report_participants(uuid) FROM PUBLIC;
DO $$
DECLARE api_role text;
BEGIN
    FOREACH api_role IN ARRAY ARRAY['anon','authenticated','service_role'] LOOP
        IF EXISTS (SELECT FROM pg_roles WHERE rolname=api_role) THEN
            EXECUTE format('REVOKE ALL ON FUNCTION public.lock_invitation_for_redemption(bytea,text),public.lock_agreement_membership(uuid,boolean),public.report_participants(uuid) FROM %I',api_role);
        END IF;
    END LOOP;
END $$;
GRANT EXECUTE ON FUNCTION public.lock_invitation_for_redemption(bytea,text),public.lock_agreement_membership(uuid,boolean),public.report_participants(uuid) TO promiseledger_app;

REVOKE ALL ON public.disputes FROM promiseledger_app;
REVOKE UPDATE ON public.profiles,public.memberships,public.terms,public.approvals,public.correction_approvals FROM promiseledger_app;
GRANT DELETE ON public.terms TO promiseledger_app;
GRANT SELECT,INSERT ON public.closure_votes TO promiseledger_app;
