-- Supplies borrowing fixture. Contact fields use the legacy unsalted encryption with the fixture key.
INSERT INTO supplies (id, name, kind, spec, campus, organization, stock, borrowed, img, deleted_at) VALUES
 (1, '西装', '正装', 'S', 2, '学生事务大厅', 5, 0, 'https://img.example.invalid/suit.jpg', NULL),
 (2, '西装', '正装', 'M', 2, '学生事务大厅', 1, 1, 'https://img.example.invalid/suit.jpg', NULL),
 (3, '衬衫', '正装', 'L', 2, 'Admin', 3, 0, '', NULL),
 (4, '领带', '正装', 'F', 1, '学生事务大厅', 2, 0, '', NULL),
 (5, '旧西装', '正装', 'XL', 2, '学生事务大厅', 0, 2, '', '2025-01-01 00:00:00'),
 (6, '雨伞', '其他', '默认', 2, '学生事务大厅', 0, 0, '', NULL),
 (7, '裙子', '正装', 'S', 2, '学生事务大厅', 4, 0, '', NULL);
INSERT INTO personal_infos (student_id, name, gender, college, dormitory, contact) VALUES
 ('202301010101', '张三', '男', '计算机学院', '6-101', '{{aes "13800000000" ""}}');
INSERT INTO borrow_records (id, name, gender, student_id, college, dormitory, contact, campus, supplies_id, count, organization, apply_time, borrow_time, return_time, status) VALUES
 (1, '张三', '男', '202301010101', '计算机学院', '6-101', '{{aes "13800000000" ""}}', 2, 1, 1, '学生事务大厅', '2025-02-01 10:00:00', NULL, NULL, 1),
 (2, '李四', '女', '202301010102', '理学院', '3-202', '{{aes "13900000000" ""}}', 2, 2, 1, '学生事务大厅', '2025-02-02 09:00:00', '2025-02-02 10:00:00', NULL, 3),
 (3, '李四', '女', '202301010102', '理学院', '3-202', '{{aes "13900000000" ""}}', 2, 1, 2, '学生事务大厅', '2025-02-03 09:00:00', NULL, NULL, 2),
 (4, '王五', '男', '202301010103', '文学院', '1-1', '{{aes "13700000000" ""}}', 2, 5, 2, '学生事务大厅', '2025-01-03 09:00:00', '2025-01-04 09:00:00', '2025-01-10 09:00:00', 4),
 (5, '张三', '男', '202301010101', '计算机学院', '6-101', '{{aes "13800000000" ""}}', 2, 6, 1, '学生事务大厅', '2025-02-05 09:00:00', '2025-02-05 10:00:00', NULL, 3),
 (6, '王五', '男', '202301010103', '文学院', '1-1', '{{aes "13700000000" ""}}', 1, 4, 1, '学生事务大厅', '2025-02-06 09:00:00', NULL, NULL, 1);
INSERT INTO qas (id, title, content, publish_time, publisher) VALUES
 (1, '如何借用', '先填写信息', '2025-01-01 00:00:00', '学生事务大厅'),
 (2, '管理员说明', '内容', '2025-01-02 00:00:00', 'Admin');
