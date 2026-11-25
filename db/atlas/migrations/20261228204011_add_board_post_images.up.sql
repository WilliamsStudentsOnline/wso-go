-- create "board_post_images" table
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
