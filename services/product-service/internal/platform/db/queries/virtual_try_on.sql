-- name: CreateVirtualTryOn :one
INSERT INTO
  virtual_try_on (
    user_id,
    person_image_url,
    cloth_image_url,
    result_image_url,
    mask_image_url,
    garment_description,
    is_checked,
    is_checked_crop,
    denoise_steps,
    seed,
    processing_time
  )
VALUES
  ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING
  id AS virtual_try_on_id,
  user_id,
  person_image_url,
  cloth_image_url,
  result_image_url,
  mask_image_url,
  garment_description,
  is_checked,
  is_checked_crop,
  denoise_steps,
  seed,
  processing_time,
  created_at;
