-- Create "areas_of_study" table
CREATE TABLE `areas_of_study` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `name` varchar(255) NOT NULL,
  `abbrev` varchar(4) NOT NULL,
  `catalog_kind` varchar(32) NULL,
  `catalog_url` varchar(255) NULL,
  `curriculum_pdf_url` varchar(255) NULL,
  `website_url` varchar(255) NULL,
  `description` text NULL,
  `department_id` int unsigned NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE INDEX `abbrev` (`abbrev`),
  INDEX `idx_areas_of_study_deleted_at` (`deleted_at`),
  UNIQUE INDEX `name` (`name`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "backfill_map_board" table
CREATE TABLE `backfill_map_board` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `source_table` varchar(255) NOT NULL,
  `source_id` int unsigned NOT NULL,
  `thread_id` int unsigned NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_backfill_map_board_deleted_at` (`deleted_at`),
  UNIQUE INDEX `idx_backfill_map_board_source` (`source_table`, `source_id`),
  INDEX `idx_backfill_map_board_thread` (`thread_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "banned_users" table
CREATE TABLE `banned_users` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `reason` varchar(255) NULL,
  `factrak` bool NULL DEFAULT 0,
  `dormtrak` bool NULL DEFAULT 0,
  `ephcatch` bool NULL DEFAULT 0,
  `bulletin_read` bool NULL DEFAULT 0,
  `bulletin_write` bool NULL DEFAULT 0,
  `ephmatch` bool NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  INDEX `idx_banned_users_deleted_at` (`deleted_at`),
  INDEX `index_banned_users_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "board_polls" table
CREATE TABLE `board_polls` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `thread_id` int unsigned NOT NULL,
  `closes_at` datetime NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_board_polls_deleted_at` (`deleted_at`),
  UNIQUE INDEX `index_board_polls_on_thread_id` (`thread_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "board_poll_options" table
CREATE TABLE `board_poll_options` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `poll_id` int unsigned NOT NULL,
  `position` int NOT NULL,
  `label` varchar(255) NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_board_poll_options_deleted_at` (`deleted_at`),
  INDEX `index_board_poll_options_on_poll_id` (`poll_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "board_poll_votes" table
CREATE TABLE `board_poll_votes` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `poll_id` int unsigned NOT NULL,
  `user_id` int unsigned NOT NULL,
  `option_id` int unsigned NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_board_poll_votes_deleted_at` (`deleted_at`),
  INDEX `index_board_poll_votes_on_option_id` (`option_id`),
  UNIQUE INDEX `index_board_poll_votes_on_poll_id_and_user_id` (`poll_id`, `user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "board_posts" table
CREATE TABLE `board_posts` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `thread_id` int unsigned NOT NULL,
  `user_id` int unsigned NOT NULL,
  `ex_user_name` varchar(255) NULL,
  `content` longtext NOT NULL,
  `is_op` bool NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  INDEX `idx_board_posts_deleted_at` (`deleted_at`),
  INDEX `index_board_posts_on_thread_id` (`thread_id`),
  INDEX `index_board_posts_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "board_post_images" table
CREATE TABLE `board_post_images` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `post_id` int unsigned NOT NULL,
  `width` int NOT NULL,
  `height` int NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_board_post_images_deleted_at` (`deleted_at`),
  INDEX `index_board_post_images_on_post_id` (`post_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "board_ride_information" table
CREATE TABLE `board_ride_information` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `thread_id` int unsigned NOT NULL,
  `offering_ride` bool NOT NULL,
  `source` varchar(255) NOT NULL,
  `destination` varchar(255) NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_board_ride_information_deleted_at` (`deleted_at`),
  UNIQUE INDEX `index_board_ride_information_on_thread_id` (`thread_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "board_threads" table
CREATE TABLE `board_threads` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `type` varchar(255) NOT NULL,
  `title` varchar(255) NOT NULL,
  `user_id` int unsigned NOT NULL,
  `ex_user_name` varchar(255) NULL,
  `replies_enabled` bool NOT NULL DEFAULT 1,
  `resolved` bool NULL,
  `starts_at` datetime NULL,
  `ends_at` datetime NULL,
  `intent` varchar(16) NULL,
  `last_active` datetime NOT NULL,
  `reply_count` int NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  INDEX `idx_board_threads_deleted_at` (`deleted_at`),
  INDEX `index_board_threads_on_intent` (`intent`),
  INDEX `index_board_threads_on_last_active` (`last_active`),
  INDEX `index_board_threads_on_type` (`type`),
  INDEX `index_board_threads_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "board_thread_books" table
CREATE TABLE `board_thread_books` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `thread_id` int unsigned NOT NULL,
  `book_id` int unsigned NOT NULL,
  `condition` varchar(16) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_board_thread_books_deleted_at` (`deleted_at`),
  INDEX `index_board_thread_books_on_book_id` (`book_id`),
  UNIQUE INDEX `index_board_thread_books_on_thread_id` (`thread_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "books" table
CREATE TABLE `books` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `title` varchar(255) NOT NULL,
  `subtitle` varchar(255) NULL,
  `authors` varchar(255) NULL,
  `publisher` varchar(255) NULL,
  `isbn` varchar(255) NOT NULL,
  `info_link` longtext NULL,
  `image_link` longtext NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_books_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "book_listings" table
CREATE TABLE `book_listings` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `book_id` int unsigned NOT NULL,
  `user_id` int unsigned NOT NULL,
  `condition` varchar(255) NULL,
  `description` longtext NULL,
  `listing_type` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_book_listings_deleted_at` (`deleted_at`),
  INDEX `index_book_listings_on_book_id` (`book_id`),
  INDEX `index_book_listings_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "bulletins" table
CREATE TABLE `bulletins` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `type` varchar(255) NOT NULL,
  `title` varchar(255) NOT NULL,
  `body` longtext NULL,
  `start_date` datetime NULL,
  `end_date` datetime NULL,
  `offer` bool NULL,
  `user_id` int unsigned NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_bulletins_deleted_at` (`deleted_at`),
  INDEX `index_bulletins_on_type` (`type`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "bulletin_rides" table
CREATE TABLE `bulletin_rides` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `body` longtext NULL,
  `date` datetime NULL,
  `offer` bool NOT NULL,
  `source` varchar(255) NOT NULL,
  `destination` varchar(255) NOT NULL,
  `user_id` int unsigned NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_bulletin_rides_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "courses" table
CREATE TABLE `courses` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `number` varchar(255) NOT NULL,
  `area_of_study_id` int unsigned NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_courses_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "course_attributes" table
CREATE TABLE `course_attributes` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `code` varchar(64) NOT NULL,
  `name` varchar(255) NOT NULL,
  `kind` varchar(32) NOT NULL,
  `area_of_study_id` int unsigned NULL,
  PRIMARY KEY (`id`),
  UNIQUE INDEX `code` (`code`),
  INDEX `idx_course_attributes_area` (`area_of_study_id`),
  INDEX `idx_course_attributes_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "course_book" table
CREATE TABLE `course_book` (
  `course_id` int unsigned NOT NULL,
  `book_id` int unsigned NOT NULL,
  PRIMARY KEY (`course_id`, `book_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "course_canonicals" table
CREATE TABLE `course_canonicals` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `crse_id` varchar(32) NOT NULL,
  `title` varchar(255) NOT NULL,
  `description` longtext NULL,
  PRIMARY KEY (`id`),
  UNIQUE INDEX `crse_id` (`crse_id`),
  INDEX `idx_course_canonicals_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "course_in_semesters" table
CREATE TABLE `course_in_semesters` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `course_canonical_id` int unsigned NOT NULL,
  `strm` int NOT NULL,
  `year` int NOT NULL,
  `term` varchar(16) NOT NULL,
  `status` varchar(32) NOT NULL,
  `source` varchar(16) NOT NULL DEFAULT 'catalog',
  `title` varchar(255) NOT NULL,
  `description` longtext NULL,
  `short_description` longtext NULL,
  `components` varchar(64) NULL,
  `class_format` longtext NULL,
  `grading_basis` varchar(16) NULL,
  `units` varchar(8) NULL,
  `campus` varchar(16) NULL,
  `attributes` varchar(1024) NULL,
  `div1` bool NOT NULL DEFAULT 0,
  `div2` bool NOT NULL DEFAULT 0,
  `div3` bool NOT NULL DEFAULT 0,
  `dpe` bool NOT NULL DEFAULT 0,
  `qfr` bool NOT NULL DEFAULT 0,
  `wac` bool NOT NULL DEFAULT 0,
  `prereqs` longtext NULL,
  `enrollment_preferences` longtext NULL,
  `requirements_evaluation` longtext NULL,
  `department_notes` longtext NULL,
  `wac_notes` longtext NULL,
  `dpe_notes` longtext NULL,
  `qfr_notes` longtext NULL,
  `extra_info` longtext NULL,
  `material_fee` longtext NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_course_in_semesters_course` (`course_canonical_id`),
  INDEX `idx_course_in_semesters_deleted_at` (`deleted_at`),
  INDEX `idx_course_in_semesters_strm` (`strm`),
  UNIQUE INDEX `idx_course_in_semesters_term` (`course_canonical_id`, `strm`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "course_listings" table
CREATE TABLE `course_listings` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `course_canonical_id` int unsigned NOT NULL,
  `subject` varchar(16) NOT NULL,
  `number` int NOT NULL,
  `letter` varchar(8) NOT NULL,
  `first_valid_year` int NOT NULL,
  `last_valid_year` int NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_course_listings_course` (`course_canonical_id`),
  INDEX `idx_course_listings_deleted_at` (`deleted_at`),
  UNIQUE INDEX `idx_course_listings_identity` (`course_canonical_id`, `subject`, `number`, `letter`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "course_offerings" table
CREATE TABLE `course_offerings` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `course_canonical_id` int unsigned NOT NULL,
  `course_in_semester_id` int unsigned NULL,
  `source` varchar(16) NOT NULL DEFAULT 'catalog',
  `strm` int NOT NULL,
  `year` int NOT NULL,
  `term` varchar(16) NOT NULL,
  `section` varchar(16) NOT NULL,
  `class_nbr` int NOT NULL,
  `title` varchar(255) NOT NULL,
  `component` varchar(32) NULL,
  `status` varchar(32) NOT NULL,
  `subject` varchar(16) NULL,
  `catalog_number` int NULL,
  `catalog_letter` varchar(8) NULL,
  `attributes` varchar(1024) NULL,
  `div1` bool NOT NULL DEFAULT 0,
  `div2` bool NOT NULL DEFAULT 0,
  `div3` bool NOT NULL DEFAULT 0,
  `dpe` bool NOT NULL DEFAULT 0,
  `qfr` bool NOT NULL DEFAULT 0,
  `wac` bool NOT NULL DEFAULT 0,
  `consent` varchar(8) NULL,
  `enrollment_limit` int NULL,
  `expected_enrollment` int NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_course_offerings_course` (`course_canonical_id`),
  INDEX `idx_course_offerings_course_in_semester` (`course_in_semester_id`),
  INDEX `idx_course_offerings_deleted_at` (`deleted_at`),
  UNIQUE INDEX `idx_course_offerings_strm_class` (`strm`, `class_nbr`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "course_offering_instructors" table
CREATE TABLE `course_offering_instructors` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `course_offering_id` int unsigned NOT NULL,
  `unix_id` varchar(100) NULL,
  `user_id` int unsigned NULL,
  `name_as_listed` varchar(255) NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_course_offering_instructors_course_offering` (`course_offering_id`),
  INDEX `idx_course_offering_instructors_deleted_at` (`deleted_at`),
  INDEX `idx_course_offering_instructors_unix` (`unix_id`),
  INDEX `idx_course_offering_instructors_user` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "course_offering_meetings" table
CREATE TABLE `course_offering_meetings` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `course_offering_id` int unsigned NOT NULL,
  `days` varchar(16) NULL,
  `start` varchar(8) NULL,
  `end` varchar(8) NULL,
  `facility` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_course_offering_meetings_course_offering` (`course_offering_id`),
  INDEX `idx_course_offering_meetings_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "departments" table
CREATE TABLE `departments` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `name` varchar(255) NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_departments_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "discussions" table
CREATE TABLE `discussions` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `last_active` datetime NULL,
  `title` varchar(255) NULL,
  `ex_user_name` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_discussions_deleted_at` (`deleted_at`),
  INDEX `index_discussions_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "dorms" table
CREATE TABLE `dorms` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `neighborhood_id` int unsigned NOT NULL,
  `name` varchar(255) NULL,
  `key_or_card` varchar(255) NULL,
  `description` longtext NULL,
  `built` int NULL,
  `capacity` int NOT NULL DEFAULT 0,
  `number_bathrooms` int NOT NULL DEFAULT 0,
  `number_singles` int NOT NULL DEFAULT 0,
  `number_doubles` int NOT NULL DEFAULT 0,
  `number_flex` int NOT NULL DEFAULT 0,
  `number_washers` int NOT NULL DEFAULT 0,
  `bathroom_ratio` double NULL,
  `average_single_area` int NULL,
  `average_double_area` int NULL,
  `mode_single_area` int NULL,
  `mode_double_area` int NULL,
  `loudness` double NULL,
  `wifi` double NULL,
  `location` double NULL,
  `satisfaction` double NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_dorms_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "dormtrak_reviews" table
CREATE TABLE `dormtrak_reviews` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `dorm_room_id` int unsigned NOT NULL,
  `comment` longtext NULL,
  `closet` longtext NULL,
  `flooring` varchar(255) NULL,
  `common_room_access` bool NULL,
  `common_room_desc` longtext NULL,
  `thermostat_access` bool NULL,
  `key_or_card` varchar(255) NULL,
  `noise` longtext NULL,
  `bed_adjustable` bool NULL,
  `private_bathroom` bool NULL,
  `bathroom_desc` longtext NULL,
  `loudness` int NULL,
  `wifi` int NULL,
  `location` int NULL,
  `satisfaction` int NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_dormtrak_reviews_deleted_at` (`deleted_at`),
  INDEX `index_dormtrak_reviews_on_dorm_room_id` (`dorm_room_id`),
  INDEX `index_dormtrak_reviews_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "dorm_rooms" table
CREATE TABLE `dorm_rooms` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `dorm_id` int unsigned NOT NULL,
  `number` varchar(255) NOT NULL,
  `closet` longtext NULL,
  `flooring` varchar(255) NULL,
  `common_room_access` bool NULL,
  `common_room_desc` longtext NULL,
  `thermostat_access` bool NULL,
  `key_or_card` varchar(255) NULL,
  `noise` longtext NULL,
  `bed_adjustable` bool NULL,
  `private_bathroom` bool NULL,
  `bathroom_desc` longtext NULL,
  `picture` varchar(255) NULL,
  `room_type` varchar(255) NOT NULL,
  `faces` varchar(255) NULL,
  `hc` bool NULL,
  `floor_number` int NULL,
  `area` int NULL,
  `walkthrough` bool NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_dorm_rooms_deleted_at` (`deleted_at`),
  INDEX `index_dorm_rooms_on_dorm_id` (`dorm_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "ephcatches" table
CREATE TABLE `ephcatches` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `seen` bool NOT NULL DEFAULT 0,
  `user_id` int unsigned NULL,
  `other_id` int unsigned NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_ephcatches_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "ephmatch_likes" table
CREATE TABLE `ephmatch_likes` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `liked_id` int unsigned NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_ephmatch_likes_deleted_at` (`deleted_at`),
  INDEX `index_ephmatch_likes_on_liked_id` (`liked_id`),
  INDEX `index_ephmatch_likes_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "ephmatch_matches" table
CREATE TABLE `ephmatch_matches` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_a_id` int unsigned NOT NULL,
  `user_b_id` int unsigned NOT NULL,
  `user_a_seen` bool NOT NULL DEFAULT 0,
  `user_b_seen` bool NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  INDEX `idx_ephmatch_matches_deleted_at` (`deleted_at`),
  INDEX `index_ephmatch_matches_on_user_a_id` (`user_a_id`),
  INDEX `index_ephmatch_matches_on_user_b_id` (`user_b_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "ephmatch_profiles" table
CREATE TABLE `ephmatch_profiles` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `description` varchar(255) NULL,
  `match_message` varchar(255) NULL,
  `location_visible` bool NOT NULL DEFAULT 1,
  `location_town` varchar(255) NULL,
  `location_state` varchar(255) NULL,
  `location_country` varchar(255) NULL,
  `messaging_platform` varchar(255) NULL,
  `messaging_username` varchar(255) NULL,
  `looking_for` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_ephmatch_profiles_deleted_at` (`deleted_at`),
  INDEX `index_ephmatch_profiles_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "ephmatch_relations" table
CREATE TABLE `ephmatch_relations` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `other_id` int unsigned NOT NULL,
  `relation` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_ephmatch_relations_deleted_at` (`deleted_at`),
  INDEX `index_ephmatch_relations_on_other_id` (`other_id`),
  INDEX `index_ephmatch_relations_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "factrak_agreements" table
CREATE TABLE `factrak_agreements` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `agrees` bool NULL,
  `factrak_survey_id` int unsigned NULL,
  `user_id` int unsigned NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_factrak_agreements_deleted_at` (`deleted_at`),
  INDEX `index_factrak_agreements_on_factrak_survey_id` (`factrak_survey_id`),
  INDEX `index_factrak_agreements_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "factrak_deficit_exemptions" table
CREATE TABLE `factrak_deficit_exemptions` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `semester_season` varchar(32) NOT NULL,
  `semester_year` int NOT NULL,
  `reason` longtext NOT NULL,
  `status` varchar(16) NOT NULL DEFAULT 'pending',
  PRIMARY KEY (`id`),
  INDEX `idx_factrak_deficit_exemptions_deleted_at` (`deleted_at`),
  INDEX `index_factrak_deficit_exemptions_on_status` (`status`),
  INDEX `index_factrak_deficit_exemptions_on_user_id_semester` (`user_id`, `semester_season`, `semester_year`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "factrak_surveys" table
CREATE TABLE `factrak_surveys` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `professor_id` int unsigned NOT NULL,
  `course_id` int unsigned NOT NULL,
  `course_canonical_id` int unsigned NULL,
  `course_offering_id` int unsigned NULL,
  `user_course_id` int unsigned NULL,
  `course_link_verification_source` varchar(32) NULL,
  `would_recommend_course` bool NULL,
  `course_workload` int NULL,
  `course_stimulating` int NULL,
  `would_take_another` bool NULL,
  `approachability` int NULL,
  `lead_lecture` int NULL,
  `promote_discussion` int NULL,
  `outside_helpfulness` int NULL,
  `mental_health_support` int NULL,
  `comment` longtext NULL,
  `flagged` bool NULL,
  `grade_received` varchar(255) NULL,
  `semester_season` varchar(255) NULL,
  `semester_year` int NULL,
  `course_format` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_factrak_surveys_deleted_at` (`deleted_at`),
  INDEX `index_factrak_surveys_on_course_canonical_id` (`course_canonical_id`),
  INDEX `index_factrak_surveys_on_course_id` (`course_id`),
  INDEX `index_factrak_surveys_on_course_link_verification_source` (`course_link_verification_source`),
  INDEX `index_factrak_surveys_on_course_offering_id` (`course_offering_id`),
  INDEX `index_factrak_surveys_on_professor_id` (`professor_id`),
  INDEX `index_factrak_surveys_on_user_course_id` (`user_course_id`),
  INDEX `index_factrak_surveys_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "feedback" table
CREATE TABLE `feedback` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NULL,
  `preferred_name` varchar(255) NULL,
  `priority` varchar(255) NOT NULL DEFAULT 'none',
  `url` varchar(255) NULL,
  `notes` longtext NOT NULL,
  `admin_notes` longtext NULL,
  `issue` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_feedback_deleted_at` (`deleted_at`),
  INDEX `index_feedback_on_priority` (`priority`),
  INDEX `index_feedback_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "goodrich_menu_items" table
CREATE TABLE `goodrich_menu_items` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `title` varchar(255) NULL,
  `description` varchar(255) NULL,
  `price` double NULL,
  `type` varchar(255) NULL,
  `category` varchar(255) NULL,
  `available` bool NULL,
  `quantity_limit` bool NOT NULL DEFAULT 0,
  `quantity` int NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_goodrich_menu_items_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "goodrich_orders" table
CREATE TABLE `goodrich_orders` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `status` int NULL,
  `phone_number` varchar(255) NULL,
  `date` varchar(255) NULL,
  `time_slot` varchar(255) NULL,
  `notes` varchar(255) NULL,
  `total_price` double NULL,
  `combo_deal` bool NOT NULL DEFAULT 0,
  `admin_notes` varchar(255) NULL,
  `payment_method` int NULL,
  `id_number` varchar(255) NULL,
  `item_list` varchar(255) NULL,
  `user_id` int unsigned NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_goodrich_orders_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "job_runs" table
CREATE TABLE `job_runs` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `job_name` varchar(128) NOT NULL,
  `trigger` varchar(32) NOT NULL,
  `triggered_by_user_id` int unsigned NULL,
  `args` longtext NULL,
  `input_file_name` varchar(255) NULL,
  `input_sha256` varchar(64) NULL,
  `status` varchar(32) NOT NULL,
  `run_at` datetime NULL,
  `started_at` datetime NULL,
  `finished_at` datetime NULL,
  `exit_status` int NULL,
  `invocation_id` varchar(64) NULL,
  `unit_name` varchar(128) NULL,
  `log_path` varchar(512) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_job_runs_deleted_at` (`deleted_at`),
  INDEX `idx_job_runs_invocation_id` (`invocation_id`),
  INDEX `idx_job_runs_job_name` (`job_name`),
  INDEX `idx_job_runs_run_at` (`run_at`),
  INDEX `idx_job_runs_status` (`status`),
  INDEX `idx_job_runs_triggered_by_user_id` (`triggered_by_user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "moderator_tasks" table
CREATE TABLE `moderator_tasks` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `requesting_user_id` int unsigned NULL,
  `task_type` varchar(255) NOT NULL,
  `task_fields` text NOT NULL,
  `task_reference` varchar(255) NOT NULL,
  `resolved_at` datetime NULL,
  `resolution` varchar(255) NULL,
  `resolved_by_user_id` int unsigned NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_moderator_tasks_deleted_at` (`deleted_at`),
  INDEX `index_moderator_tasks_on_requesting_user_id` (`requesting_user_id`),
  INDEX `index_moderator_tasks_on_resolved_at` (`resolved_at`),
  INDEX `index_moderator_tasks_on_resolved_by_user_id` (`resolved_by_user_id`),
  INDEX `index_moderator_tasks_on_task_reference` (`task_reference`),
  INDEX `index_moderator_tasks_on_task_type` (`task_type`),
  INDEX `index_moderator_tasks_on_task_type_task_reference_resolved_at` (`task_type`, `task_reference`, `resolved_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "neighborhoods" table
CREATE TABLE `neighborhoods` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `name` varchar(255) NULL,
  `trakked` bool NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  INDEX `idx_neighborhoods_deleted_at` (`deleted_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "notification_settings" table
CREATE TABLE `notification_settings` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `enable_notifications` bool NULL,
  `salmon_notify` bool NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_notification_settings_deleted_at` (`deleted_at`),
  INDEX `index_notification_settings_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "notification_tokens" table
CREATE TABLE `notification_tokens` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `type` varchar(255) NULL,
  `token` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_notification_tokens_deleted_at` (`deleted_at`),
  INDEX `index_notification_tokens_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "offices" table
CREATE TABLE `offices` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `number` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_offices_deleted_at` (`deleted_at`),
  UNIQUE INDEX `number` (`number`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "posts" table
CREATE TABLE `posts` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `discussion_id` int unsigned NOT NULL,
  `content` longtext NOT NULL,
  `ex_user_name` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_posts_deleted_at` (`deleted_at`),
  INDEX `index_posts_on_discussion_id` (`discussion_id`),
  INDEX `index_posts_on_user_id` (`user_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "tags" table
CREATE TABLE `tags` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `name` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_tags_deleted_at` (`deleted_at`),
  UNIQUE INDEX `name` (`name`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "tags_users" table
CREATE TABLE `tags_users` (
  `user_id` int unsigned NOT NULL,
  `tag_id` int unsigned NOT NULL,
  PRIMARY KEY (`user_id`, `tag_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "users" table
CREATE TABLE `users` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `type` varchar(255) NULL,
  `name` varchar(255) NULL,
  `cell_phone` varchar(255) NULL,
  `campus_phone_ext` varchar(255) NULL,
  `unix_id` varchar(100) NOT NULL,
  `williams_email` varchar(255) NULL,
  `title` varchar(255) NULL,
  `visible` bool NOT NULL DEFAULT 1,
  `class_year` int NULL,
  `nickname` varchar(255) NULL,
  `dorm_visible` bool NOT NULL DEFAULT 1,
  `home_town` varchar(255) NULL,
  `home_zip` varchar(255) NULL,
  `home_phone` varchar(255) NULL,
  `home_state` varchar(255) NULL,
  `home_country` varchar(255) NULL,
  `home_visible` bool NOT NULL DEFAULT 1,
  `photo_hidden` bool NOT NULL DEFAULT 0,
  `major` varchar(255) NULL,
  `su_box` varchar(255) NULL,
  `entry` varchar(255) NULL,
  `admin` bool NOT NULL DEFAULT 0,
  `factrak_admin` bool NOT NULL DEFAULT 0,
  `has_accepted_factrak_policy` bool NOT NULL DEFAULT 0,
  `has_accepted_dormtrak_policy` bool NOT NULL DEFAULT 0,
  `department_id` int unsigned NULL,
  `office_id` int unsigned NULL,
  `dorm_room_id` int unsigned NULL,
  `pronoun` varchar(255) NULL,
  `pronoun_override` varchar(255) NULL,
  `at_williams` bool NOT NULL DEFAULT 1,
  `off_cycle` bool NOT NULL DEFAULT 0,
  `factrak_survey_deficit` int NULL,
  `on_campus_semesters` int NOT NULL DEFAULT 0,
  `opt_out_ephcatch` bool NOT NULL DEFAULT 0,
  `ephcatch_eligibility` bool NOT NULL DEFAULT 0,
  `off_campus` bool NOT NULL DEFAULT 0,
  `search_fields` varchar(255) NULL DEFAULT '',
  `campus_status` varchar(255) NULL,
  `williams_id` varchar(255) NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_users_deleted_at` (`deleted_at`),
  INDEX `index_rooms_on_dorm_room_id` (`dorm_room_id`),
  UNIQUE INDEX `unix_id` (`unix_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "user_areaOfStudy" table
CREATE TABLE `user_areaOfStudy` (
  `user_id` int unsigned NOT NULL,
  `area_of_study_id` int unsigned NOT NULL,
  PRIMARY KEY (`user_id`, `area_of_study_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "user_courses" table
CREATE TABLE `user_courses` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_id` int unsigned NOT NULL,
  `course_canonical_id` int unsigned NOT NULL,
  `course_in_semester_id` int unsigned NULL,
  `hidden` bool NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  INDEX `idx_user_courses_course` (`course_canonical_id`),
  INDEX `idx_user_courses_deleted_at` (`deleted_at`),
  UNIQUE INDEX `idx_user_courses_term` (`user_id`, `course_in_semester_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- Create "user_course_offerings" table
CREATE TABLE `user_course_offerings` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL,
  `updated_at` datetime NULL,
  `deleted_at` datetime NULL,
  `user_course_id` int unsigned NOT NULL,
  `course_offering_id` int unsigned NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_user_course_offerings_course_offering` (`course_offering_id`),
  INDEX `idx_user_course_offerings_deleted_at` (`deleted_at`),
  UNIQUE INDEX `idx_user_course_offerings_pair` (`user_course_id`, `course_offering_id`)
) CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
