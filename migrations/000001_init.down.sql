DROP TABLE IF EXISTS dead_letters,outbox_messages,audit_events,idempotency_keys,refresh_tokens,reputations,reviews,performances,schedule_locks,agreements,applications,show_requests,venues,bands,users CASCADE;
DROP FUNCTION IF EXISTS reject_audit_mutation();
