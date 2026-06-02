-- +goose Up
UPDATE users
SET password_hash = '$2a$10$9NDJDrv1IAYksSXkEpnGeOuuDos1jOHlUa9sqiUaYy2cwnOzI.uw2',
    updated_at = now()
WHERE email = 'admin@qumra.local';

UPDATE store_settings
SET static_qris_payload = '0002010102115204581253033605802ID5905QUMRA6007JAKARTA6304ABCD',
    updated_at = now()
WHERE store_name = 'QUMRA'
  AND static_qris_payload = '';

-- +goose Down
UPDATE users
SET password_hash = '$2a$12$development.placeholder.hash.replace.in.batch3',
    updated_at = now()
WHERE email = 'admin@qumra.local';

UPDATE store_settings
SET static_qris_payload = '',
    updated_at = now()
WHERE store_name = 'QUMRA'
  AND static_qris_payload = '0002010102115204581253033605802ID5905QUMRA6007JAKARTA6304ABCD';
