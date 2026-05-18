ALTER TABLE virtual_try_on
  DROP COLUMN garment_description,
  DROP COLUMN is_checked,
  DROP COLUMN is_checked_crop,
  DROP COLUMN denoise_steps,
  DROP COLUMN seed,
  DROP COLUMN mask_image_url,
  ADD COLUMN cloth_type TEXT NOT NULL DEFAULT '',
  ADD COLUMN num_inference_steps BIGINT NOT NULL DEFAULT 30;
