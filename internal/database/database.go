package database

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDB(dsn string) {
	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}

	createTables()
}

func createTables() {
	queries := []string{
		"CREATE TABLE IF NOT EXISTS users (id BIGINT AUTO_INCREMENT PRIMARY KEY, username VARCHAR(50), customer_number VARCHAR(100) UNIQUE NOT NULL, contact_id VARCHAR(100) UNIQUE NOT NULL, pub_key_ed VARBINARY(32) NOT NULL, priv_key_ed VARBINARY(64) NOT NULL, pub_key_x VARBINARY(32) NOT NULL, priv_key_x VARBINARY(32) NOT NULL, theme VARCHAR(20) DEFAULT 'midnight', display_name VARCHAR(50), profile_picture MEDIUMBLOB) ENGINE=InnoDB;",
		"CREATE TABLE IF NOT EXISTS contacts (user_id BIGINT, friend_id BIGINT, status VARCHAR(20) DEFAULT 'pending', PRIMARY KEY (user_id, friend_id), FOREIGN KEY (user_id) REFERENCES users(id), FOREIGN KEY (friend_id) REFERENCES users(id)) ENGINE=InnoDB;",
		"CREATE TABLE IF NOT EXISTS groups (id BIGINT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(100)) ENGINE=InnoDB;",
		"CREATE TABLE IF NOT EXISTS group_members (group_id BIGINT, user_id BIGINT, PRIMARY KEY (group_id, user_id), FOREIGN KEY (group_id) REFERENCES groups(id), FOREIGN KEY (user_id) REFERENCES users(id)) ENGINE=InnoDB;",
		"CREATE TABLE IF NOT EXISTS blocks (blocker_id BIGINT, blocked_id BIGINT, PRIMARY KEY (blocker_id, blocked_id), FOREIGN KEY (blocker_id) REFERENCES users(id), FOREIGN KEY (blocked_id) REFERENCES users(id)) ENGINE=InnoDB;",
		"CREATE TABLE IF NOT EXISTS servers (id BIGINT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(100), owner_id BIGINT, FOREIGN KEY (owner_id) REFERENCES users(id)) ENGINE=InnoDB;",
		"CREATE TABLE IF NOT EXISTS roles (id BIGINT AUTO_INCREMENT PRIMARY KEY, server_id BIGINT, name VARCHAR(50), color VARCHAR(7), FOREIGN KEY (server_id) REFERENCES servers(id)) ENGINE=InnoDB;",
		"CREATE TABLE IF NOT EXISTS channels (id BIGINT AUTO_INCREMENT PRIMARY KEY, server_id BIGINT, name VARCHAR(50), FOREIGN KEY (server_id) REFERENCES servers(id)) ENGINE=InnoDB;",
		"CREATE TABLE IF NOT EXISTS server_members (server_id BIGINT, user_id BIGINT, role_id BIGINT, PRIMARY KEY (server_id, user_id), FOREIGN KEY (server_id) REFERENCES servers(id), FOREIGN KEY (user_id) REFERENCES users(id), FOREIGN KEY (role_id) REFERENCES roles(id)) ENGINE=InnoDB;",
		"CREATE TABLE IF NOT EXISTS messages (id BIGINT AUTO_INCREMENT PRIMARY KEY, sender_id BIGINT NOT NULL, receiver_id BIGINT NOT NULL, group_id BIGINT DEFAULT NULL, channel_id BIGINT DEFAULT NULL, content BLOB NOT NULL, nonce BLOB NOT NULL, signature BLOB NOT NULL, msg_type VARCHAR(10) DEFAULT 'text', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, FOREIGN KEY (sender_id) REFERENCES users(id), FOREIGN KEY (receiver_id) REFERENCES users(id)) ENGINE=InnoDB;",
		"CREATE INDEX idx_chat_history ON messages(sender_id, receiver_id, created_at);",
		"CREATE INDEX idx_chat_history_rev ON messages(receiver_id, sender_id, created_at);",
		"ALTER TABLE messages ADD COLUMN msg_type VARCHAR(10) DEFAULT 'text';",
		"ALTER TABLE messages ADD COLUMN group_id BIGINT DEFAULT NULL;",
		"ALTER TABLE messages ADD COLUMN channel_id BIGINT DEFAULT NULL;",
		"ALTER TABLE users ADD COLUMN theme VARCHAR(20) DEFAULT 'midnight';",
		"ALTER TABLE users ADD COLUMN display_name VARCHAR(50) DEFAULT '';",
		"ALTER TABLE users ADD COLUMN profile_picture MEDIUMBLOB;",
		"ALTER TABLE contacts ADD COLUMN status VARCHAR(20) DEFAULT 'pending';",
		"ALTER TABLE servers ADD COLUMN invite_code VARCHAR(50) UNIQUE;",
	}

	for _, q := range queries {
		DB.Exec(q)
	}
}
