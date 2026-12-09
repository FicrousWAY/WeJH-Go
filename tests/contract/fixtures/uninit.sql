-- Uninitialized system: no initKey row, so CheckInit rejects and CheckUninit admits.
INSERT INTO configs (`key`, `value`, update_time) VALUES ('encryptKey', '{{key}}', '2024-01-01 00:00:00');
INSERT INTO users (id, username, type, student_id, jh_password, wechat_open_id, union_id, lib_password, zf_password, device_id, phone_num, yxy_uid, oauth_password, create_time, theme_preference) VALUES
 (1, 'admin', 3, '', '{{sha256 "adminpass"}}', '', '', '', '', '', '', '', '', '2024-01-02 03:04:05', 'auto');
