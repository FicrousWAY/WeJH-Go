-- 000002_lookup_indexes: secondary indexes for the lookups the application runs on every request (D-056).
--
-- The baseline schema has no secondary index except idx_supplies_deleted_at, so logins, lessons, home items, theme
-- permissions, borrow records and subscriptions scanned whole tables. Measured with 50,000 users
-- (doc/refactor/reports/perf): login read 25,006 rows, lesson/get 50,001, theme/get 50,007.
--
-- Rules followed:
--   * Indexes only: no column, constraint, default or data changes; none of them is UNIQUE (legacy data may hold
--     duplicates and the code keeps the legacy "smallest primary key wins" lookups).
--   * The text columns are longtext, so they need a prefix. 32 characters cover student ids, user names and openids
--     completely; rows with an equal prefix stay in primary key order, so queries without ORDER BY keep their order.
--   * ALGORITHM=INPLACE, LOCK=NONE: MySQL must build them online, and refuses instead of blocking writes if it cannot.
--
-- The legacy binary keeps working on this schema (AutoMigrate neither needs nor drops these indexes), so an
-- application rollback does not require removing them. To undo by hand: ALTER TABLE ... DROP INDEX <name>.

ALTER TABLE `users`
  ADD KEY `idx_users_username` (`username`(32)),
  ADD KEY `idx_users_student_id` (`student_id`(32)),
  ADD KEY `idx_users_wechat_open_id` (`wechat_open_id`(32)),
  ALGORITHM=INPLACE, LOCK=NONE;

ALTER TABLE `lessons`
  ADD KEY `idx_lessons_username` (`username`(32)),
  ALGORITHM=INPLACE, LOCK=NONE;

ALTER TABLE `customize_homes`
  ADD KEY `idx_customize_homes_username` (`username`(32)),
  ALGORITHM=INPLACE, LOCK=NONE;

ALTER TABLE `theme_permissions`
  ADD KEY `idx_theme_permissions_student_id` (`student_id`(32)),
  ALGORITHM=INPLACE, LOCK=NONE;

-- (status, apply_time DESC) is the admin list order; it turns a full scan plus sort into a 20-row index read.
ALTER TABLE `borrow_records`
  ADD KEY `idx_borrow_records_student_id` (`student_id`(32)),
  ADD KEY `idx_borrow_records_status_apply_time` (`status`, `apply_time` DESC),
  ALGORITHM=INPLACE, LOCK=NONE;

-- Lists and counts always exclude processed records, which accumulate over time.
ALTER TABLE `lost_and_found_records`
  ADD KEY `idx_lost_and_found_records_is_processed` (`is_processed`),
  ALGORITHM=INPLACE, LOCK=NONE;

-- The subscription counter is an UPDATE by user; without an index it locked every row of the table.
ALTER TABLE `low_battery_alert_subscriptions`
  ADD KEY `idx_low_battery_alert_subscriptions_user_id` (`user_id`),
  ALGORITHM=INPLACE, LOCK=NONE;
