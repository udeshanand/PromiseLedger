package database

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

func VerifyRuntime(ctx context.Context, pool *pgxpool.Pool) error {
	var safe bool
	err := pool.QueryRow(ctx, `SELECT current_user='promiseledger_runtime' AND session_user=current_user
		AND NOT (r.rolsuper OR r.rolbypassrls OR r.rolcreaterole OR r.rolcreatedb OR r.rolreplication)
		AND pg_has_role(current_user,'promiseledger_app','USAGE')
		AND NOT has_schema_privilege(current_user,'public','CREATE')
		AND NOT has_database_privilege(current_user,current_database(),'CREATE')
		AND NOT EXISTS (SELECT FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind='r'
		    AND (pg_has_role(current_user,c.relowner,'MEMBER') OR (c.relrowsecurity AND NOT row_security_active(c.oid))))
		AND has_function_privilege(current_user,to_regprocedure('public.lock_invitation_for_redemption(bytea,text)'),'EXECUTE')
		AND has_function_privilege(current_user,to_regprocedure('public.report_participants(uuid)'),'EXECUTE')
		AND NOT EXISTS (SELECT FROM pg_roles inherited WHERE pg_has_role(current_user,inherited.oid,'MEMBER')
		    AND inherited.rolname NOT IN ('promiseledger_runtime','promiseledger_app'))
		AND NOT EXISTS (SELECT FROM pg_roles app WHERE app.rolname='promiseledger_app'
		    AND (app.rolcanlogin OR app.rolsuper OR app.rolbypassrls OR app.rolcreaterole OR app.rolcreatedb OR app.rolreplication))
		AND NOT EXISTS (SELECT FROM pg_auth_members m WHERE m.member=r.oid AND m.admin_option)
	FROM pg_roles r WHERE r.rolname=current_user`).Scan(&safe)
	if err != nil || !safe {
		return errors.New("restricted database runtime identity or permissions could not be verified")
	}
	return nil
}
