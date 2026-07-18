-- schema.sql
-- Single source of truth for the database schema.
-- Edit this file to make schema changes, then run:
--   atlas migrate diff --env local <migration_name>

CREATE TABLE `users` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name`          VARCHAR(255)    NOT NULL,
  `email`         VARCHAR(255)    NOT NULL,
  `password_hash` VARCHAR(255)    NOT NULL,
  `created_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_users_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `plans` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `title`       VARCHAR(255)    NOT NULL,
  `description` TEXT,
  `destination` VARCHAR(255),
  `start_date`  DATE,
  `end_date`    DATE,
  `budget`      INT,
  `visibility`  ENUM('public','private','limited') NOT NULL DEFAULT 'private',
  `owner_id`    BIGINT UNSIGNED NOT NULL,
  `created_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_plans_owner_id` (`owner_id`),
  KEY `idx_plans_visibility` (`visibility`),
  CONSTRAINT `fk_plans_owner` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `trip_groups` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name`        VARCHAR(255)    NOT NULL,
  `description` TEXT,
  `plan_id`     BIGINT UNSIGNED,
  `owner_id`    BIGINT UNSIGNED NOT NULL,
  `created_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_trip_groups_owner_id` (`owner_id`),
  CONSTRAINT `fk_trip_groups_plan`  FOREIGN KEY (`plan_id`)  REFERENCES `plans` (`id`)  ON DELETE SET NULL,
  CONSTRAINT `fk_trip_groups_owner` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`)  ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `group_members` (
  `group_id`  BIGINT UNSIGNED NOT NULL,
  `user_id`   BIGINT UNSIGNED NOT NULL,
  `role`      ENUM('owner','member') NOT NULL DEFAULT 'member',
  `joined_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`group_id`, `user_id`),
  CONSTRAINT `fk_group_members_group` FOREIGN KEY (`group_id`) REFERENCES `trip_groups` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_group_members_user`  FOREIGN KEY (`user_id`)  REFERENCES `users` (`id`)       ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `plan_activities` (
  `id`             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `plan_id`        BIGINT UNSIGNED NOT NULL,
  `date`           DATE            NOT NULL,
  `start_time`     TIME,
  `end_time`       TIME,
  `title`          VARCHAR(255)    NOT NULL,
  `description`    TEXT,
  `location`       VARCHAR(255),
  `category`       ENUM('transport','sightseeing','meal','accommodation','activity','shopping','other') NOT NULL DEFAULT 'activity',
  `sort_order`     INT             NOT NULL DEFAULT 0,
  `estimated_cost` INT,
  `memo`           TEXT,
  `created_by`     BIGINT UNSIGNED NOT NULL,
  `created_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_plan_activities_plan_id` (`plan_id`),
  KEY `idx_plan_activities_date` (`date`),
  KEY `idx_plan_activities_sort` (`plan_id`, `date`, `sort_order`),
  CONSTRAINT `fk_plan_activities_plan` FOREIGN KEY (`plan_id`) REFERENCES `plans` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_plan_activities_creator` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `schedule_items` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `group_id`    BIGINT UNSIGNED NOT NULL,
  `title`       VARCHAR(255)    NOT NULL,
  `description` TEXT,
  `location`    VARCHAR(255),
  `start_time`  DATETIME        NOT NULL,
  `end_time`    DATETIME,
  `type`        ENUM('transport','accommodation','activity','meal','other') NOT NULL DEFAULT 'activity',
  `created_by`  BIGINT UNSIGNED NOT NULL,
  `created_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_schedule_items_group_id`   (`group_id`),
  KEY `idx_schedule_items_start_time` (`start_time`),
  CONSTRAINT `fk_schedule_items_group`   FOREIGN KEY (`group_id`)   REFERENCES `trip_groups` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_schedule_items_creator` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`)       ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
