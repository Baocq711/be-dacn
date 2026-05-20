DROP TRIGGER IF EXISTS trg_return_requests__set_updated_at ON return_requests;

DROP INDEX IF EXISTS idx_return_request_items__order_item_id;

DROP INDEX IF EXISTS idx_return_request_items__return_request_id;

DROP TABLE IF EXISTS return_request_items;

DROP INDEX IF EXISTS idx_return_requests__status_created_at;

DROP INDEX IF EXISTS idx_return_requests__user_id_created_at;

DROP INDEX IF EXISTS idx_return_requests__order_id;

DROP TABLE IF EXISTS return_requests;

DROP TYPE IF EXISTS return_item_condition;

DROP TYPE IF EXISTS refund_method;

DROP TYPE IF EXISTS return_reason_code;

DROP TYPE IF EXISTS return_status;
