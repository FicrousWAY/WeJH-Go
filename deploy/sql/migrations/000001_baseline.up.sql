-- 000001_baseline: WeJH-Go business schema baseline (Step 4.1, decision D-008).
--
-- Source: the schema the pre-refactor project creates itself. The frozen legacy binary (commit 5e35679,
-- gorm AutoMigrate of app/models) ran in a disposable MySQL 9.7.4 database; every business table was
-- captured with SHOW CREATE TABLE (doc/refactor/reports/4.1-a1/captured-ddl.sql). Only the
-- data-dependent AUTO_INCREMENT=N table option was removed.
--
-- Reviewed 2026-11-24. Deliberately preserved legacy details (do not "fix" here; use a new migration):
--   * gorm `comment:'...'` tags produced comments that contain the quotes, e.g. COMMENT '''发布时间'''.
--   * users.create_time and supplies.deleted_at are datetime(3) (gorm/driver default precision 3);
--     every other time column is timestamp NULL.
--   * personal_infos uses student_id varchar(191) as primary key; no other unique keys exist.
--   * Most text columns are longtext NULL without defaults; no foreign keys.
--
-- Apply with (from deploy/sql): go run ./cmd/dbmigrate -dsn '<user>:<pass>@tcp(<host>:<port>)/<db>' up
-- Existing databases must NOT run this file: use `dbmigrate adopt`, which verifies the live schema
-- against this baseline and only then records version 1. There is intentionally no down migration.

CREATE TABLE `announcements` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `title` longtext,
  `content` longtext,
  `publish_time` timestamp NULL DEFAULT NULL COMMENT '''发布时间''',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `app_lists` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `title` longtext,
  `route` longtext,
  `background_color` longtext,
  `icon` longtext,
  `require` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `borrow_records` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `name` longtext,
  `gender` longtext,
  `student_id` longtext,
  `college` longtext,
  `dormitory` longtext,
  `contact` longtext,
  `campus` tinyint unsigned DEFAULT NULL,
  `supplies_id` bigint DEFAULT NULL,
  `count` bigint unsigned DEFAULT NULL,
  `organization` longtext,
  `apply_time` timestamp NULL DEFAULT NULL,
  `borrow_time` timestamp NULL DEFAULT NULL,
  `return_time` timestamp NULL DEFAULT NULL,
  `status` bigint DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `configs` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `key` longtext,
  `value` longtext,
  `update_time` timestamp NULL DEFAULT NULL COMMENT '''设置时间''',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `customize_homes` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `username` longtext,
  `content` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `lessons` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `username` longtext,
  `campus` longtext,
  `lesson_name` longtext,
  `lesson_place` longtext,
  `sections` longtext,
  `week` longtext,
  `weekday` longtext,
  `term` longtext,
  `year` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `lost_and_found_records` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `type` tinyint(1) DEFAULT NULL,
  `campus` longtext,
  `kind` longtext,
  `publish_time` timestamp NULL DEFAULT NULL,
  `is_processed` tinyint(1) DEFAULT NULL,
  `img1` longtext,
  `img2` longtext,
  `img3` longtext,
  `publisher` longtext,
  `item_name` longtext,
  `lost_or_found_place` longtext,
  `lost_or_found_time` longtext,
  `pickup_place` longtext,
  `contact` longtext,
  `introduction` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `lost_kinds` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `kind_name` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `low_battery_alert_subscriptions` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint DEFAULT NULL,
  `campus` longtext,
  `threshold` bigint DEFAULT NULL,
  `count` bigint DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `notices` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `title` longtext,
  `publish_time` timestamp NULL DEFAULT NULL,
  `img1` longtext,
  `img2` longtext,
  `img3` longtext,
  `publisher` longtext,
  `content` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `personal_infos` (
  `name` longtext,
  `gender` longtext,
  `student_id` varchar(191) NOT NULL,
  `college` longtext,
  `dormitory` longtext,
  `contact` longtext,
  PRIMARY KEY (`student_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `qas` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `title` longtext,
  `content` longtext,
  `publish_time` timestamp NULL DEFAULT NULL,
  `publisher` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `school_bus_search_records` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `username` longtext,
  `departure` longtext,
  `destination` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `school_buses` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `line` longtext,
  `departure` longtext,
  `destination` longtext,
  `type` bigint DEFAULT NULL,
  `start_time` longtext,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `supplies` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `name` longtext,
  `kind` longtext,
  `spec` longtext,
  `campus` tinyint unsigned DEFAULT NULL,
  `organization` longtext,
  `stock` bigint unsigned DEFAULT NULL,
  `borrowed` bigint unsigned DEFAULT NULL,
  `img` longtext,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_supplies_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `theme_permissions` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `student_id` longtext,
  `current_theme_id` bigint DEFAULT NULL,
  `current_theme_dark_id` bigint DEFAULT NULL,
  `theme_permission` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `themes` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `name` longtext,
  `type` longtext,
  `is_dark_mode` tinyint(1) DEFAULT NULL,
  `theme_config` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `users` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `username` longtext,
  `type` bigint DEFAULT NULL,
  `student_id` longtext,
  `jh_password` longtext,
  `wechat_open_id` longtext,
  `union_id` longtext,
  `lib_password` longtext,
  `zf_password` longtext,
  `device_id` longtext,
  `phone_num` longtext,
  `yxy_uid` longtext,
  `oauth_password` longtext,
  `create_time` datetime(3) DEFAULT NULL,
  `theme_preference` varchar(10) DEFAULT 'auto' COMMENT '''主题偏好''',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

