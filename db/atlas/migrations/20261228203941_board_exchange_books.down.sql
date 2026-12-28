-- reverse: create "board_thread_books" table
DROP TABLE `board_thread_books`;
-- reverse: modify "board_threads" table
ALTER TABLE `board_threads` DROP INDEX `index_board_threads_on_intent`, DROP COLUMN `intent`;
