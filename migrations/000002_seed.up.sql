INSERT INTO users(id,email,display_name,password_hash,roles) VALUES
('user-band','band@example.local','夜航信号','$2a$10$7EqJtq98hPqEX7fNZaFWoO5P0Umg8mJtGf6Fh2vJGKjmLhT7W6O3K',ARRAY['band_member']),
('user-venue','venue@example.local','红砖现场','$2a$10$7EqJtq98hPqEX7fNZaFWoO5P0Umg8mJtGf6Fh2vJGKjmLhT7W6O3K',ARRAY['venue_owner'])
ON CONFLICT(id) DO NOTHING;
