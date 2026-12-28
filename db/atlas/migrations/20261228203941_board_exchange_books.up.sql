-- modify "board_threads" table
ALTER TABLE `board_threads` ADD COLUMN `intent` varchar(16) NULL AFTER `ends_at`, ADD INDEX `index_board_threads_on_intent` (`intent`);
-- create "board_thread_books" table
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
