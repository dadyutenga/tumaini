-- =====================================================================
-- 390_remove_compliance_extras.sql — Access reviews, privacy requests, legal holds and the
-- retention schedule were built for a hosted product serving many businesses. This system is
-- for one owner, and no screen, job or rule used them. Removed on the owner's decision of
-- 30 November 2026 (requirements checklist X-05).
--
-- The one decision kept in app.retention_policies (audit log and login history are kept for
-- five years, migration 320) is recorded in docs/backup-and-dr.md. Nothing deletes them.
-- =====================================================================
SET search_path = app, public;

-- No CASCADE: if anything still depended on these, this migration stops instead of
-- removing it silently. Their triggers and row-security policies go with the tables.
DROP TABLE app.access_review_items;
DROP TABLE app.access_reviews;
DROP TABLE app.privacy_requests;
DROP TABLE app.legal_holds;
DROP TABLE app.retention_policies;

DROP TYPE app.access_review_status;
DROP TYPE app.privacy_request_type;
DROP TYPE app.privacy_request_status;
