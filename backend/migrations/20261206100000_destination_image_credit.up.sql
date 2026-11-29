-- Destination hero photos come from Wikimedia Commons (free licences that require crediting the author and licence).
-- {author, license, license_url, source_url}; NULL when there is no photo (the drawn poster is shown instead).
ALTER TABLE destinations ADD COLUMN hero_image_credit JSONB;
