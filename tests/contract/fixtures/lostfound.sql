-- Named ForU / student-affairs accounts (publisher mapping depends on these usernames), kinds and records.
INSERT INTO users (id, username, type, student_id, jh_password, wechat_open_id, union_id, lib_password, zf_password, device_id, phone_num, yxy_uid, oauth_password, create_time, theme_preference) VALUES
 (7, 'zhforu', 2, '', '{{sha256 "forupass"}}', '', '', '', '', '', '', '', '', '2024-01-02 03:04:05', 'auto'),
 (8, 'pfforu', 2, '', '{{sha256 "forupass"}}', '', '', '', '', '', '', '', '', '2024-01-02 03:04:05', 'auto'),
 (9, 'pfstuac', 4, '', '{{sha256 "stuacpass"}}', '', '', '', '', '', '', '', '', '2024-01-02 03:04:05', 'auto');
INSERT INTO lost_kinds (id, kind_name) VALUES (1, '证件'), (2, '电子产品');
INSERT INTO lost_and_found_records (id, type, campus, kind, publish_time, is_processed, img1, img2, img3, publisher, item_name, lost_or_found_place, lost_or_found_time, pickup_place, contact, introduction) VALUES
 (1, 1, '屏峰', '证件', '2025-01-01 10:00:00', 0, 'https://img.example.invalid/a.jpg', '', '', '“For You”工程 屏峰校区', '学生证', '图书馆', '上午', '服务台', '', '蓝色'),
 (2, 0, '屏峰', '电子产品', '2025-01-02 10:00:00', 0, '', '', '', '“For You”工程 朝晖校区', '耳机', '食堂', '中午', '', 'qq', ''),
 (3, 1, '朝晖', '证件', '2025-01-03 10:00:00', 0, '', '', '', '“For You”工程 朝晖校区', '身份证', '操场', '下午', '门卫', '', ''),
 (4, 1, '屏峰', '证件', '2025-01-04 10:00:00', 1, '', '', '', '“For You”工程 屏峰校区', '已处理', 'x', 'x', 'x', '', ''),
 (5, 1, '屏峰', '证件', '2025-01-05 10:00:00', 0, '', '', '', '屏峰学生事务大厅', '饭卡', '教室', '晚上', '大厅', '', '');
INSERT INTO notices (id, title, publish_time, img1, img2, img3, publisher, content) VALUES
 (1, '通知一', '2025-01-01 08:00:00', '', '', '', '"For You" 工程', '内容一'),
 (2, '通知二', '2025-01-03 08:00:00', 'https://img.example.invalid/n.jpg', '', '', 'Admin', '内容二');
