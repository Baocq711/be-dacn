-- name: CreateVirtualTryOn :one
INSERT INTO
  virtual_try_on (
    user_id,
    person_image_url,
    cloth_image_url,
    result_image_url,
    cloth_type,
    num_inference_steps,
    processing_time
  )
VALUES
  ($1, $2, $3, $4, $5, $6, $7)
RETURNING
  id AS virtual_try_on_id,
  user_id,
  person_image_url,
  cloth_image_url,
  result_image_url,
  cloth_type,
  num_inference_steps,
  processing_time,
  created_at;
