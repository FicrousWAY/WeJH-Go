-- Shared initialized-system fixture. Tables are created by each binary at startup (the frozen
-- legacy binary runs its original AutoMigrate in its own disposable schema); this file only seeds rows.
-- Template functions: {{sha256 "pw"}} legacy password digest, {{aes "plain" "<jh_password digest>"}} legacy salted ciphertext.
INSERT INTO configs (`key`, `value`, update_time) VALUES
 ('initKey', 'True', '2024-01-01 00:00:00'),
 ('encryptKey', '{{key}}', '2024-01-01 00:00:00'),
 ('termYearKey', '2025', '2024-01-01 00:00:00'),
 ('termKey', '上', '2024-01-01 00:00:00'),
 ('termStartDate', '2025-09-08', '2024-01-01 00:00:00'),
 ('scoreTermYearKey', '2024', '2024-01-01 00:00:00'),
 ('scoreTermKey', '下', '2024-01-01 00:00:00'),
 ('schoolBusUrlKey', 'https://bus.example.invalid/', '2024-01-01 00:00:00'),
 ('jpgUrlKey', 'https://img.example.invalid/', '2024-01-01 00:00:00'),
 ('fileUrlKey', 'https://file.example.invalid/', '2024-01-01 00:00:00'),
 ('registerTipsKey', '注册提示', '2024-01-01 00:00:00'),
 ('busConfigUrlKey', 'https://bus-config.example.invalid/config.json', '2024-01-01 00:00:00');

INSERT INTO users (id, username, type, student_id, jh_password, wechat_open_id, union_id, lib_password, zf_password, device_id, phone_num, yxy_uid, oauth_password, create_time, theme_preference) VALUES
 (1, 'admin', 3, '', '{{sha256 "adminpass"}}', '', '', '', '', '', '', '', '', '2024-01-02 03:04:05', 'auto'),
 (2, 'foru', 2, '', '{{sha256 "forupass"}}', '', '', '', '', '', '', '', '', '2024-01-02 03:04:05', 'auto'),
 (3, 'stuac', 4, '', '{{sha256 "stuacpass"}}', '', '', '', '', '', '', '', '', '2024-01-02 03:04:05', 'dark'),
 (4, '202301010101', 0, '202301010101', '{{sha256 "stupass"}}', 'openid-student-1', '', '', '{{aes "zf-secret" (sha256 "stupass")}}', '', '{{aes "13800000000" (sha256 "stupass")}}', 'yxy-uid-1', '', '2024-01-02 03:04:05', 'light'),
 (5, '202301010102', 0, '202301010102', '{{sha256 "stupass2"}}', '', '', '', '', '', '', '', '{{aes "oauth-secret" (sha256 "stupass2")}}', '2024-01-02 03:04:05', 'auto'),
 (6, '202301010103', 1, '202301010103', '{{sha256 "stupass3"}}', '', '', '', '', '', '', '', '', '2024-01-02 03:04:05', 'auto');
