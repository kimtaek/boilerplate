CREATE TABLE users (
 id BIGINT PRIMARY KEY AUTO_INCREMENT,
 email VARCHAR(254) NOT NULL UNIQUE,
 username VARCHAR(100) NOT NULL,
 password_hash VARCHAR(255) NOT NULL,
 status INTEGER NOT NULL CHECK (status IN (1, 2)),
 created_ts BIGINT NOT NULL,
 updated_ts BIGINT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
CREATE TABLE roles (
 id BIGINT PRIMARY KEY AUTO_INCREMENT,
 code VARCHAR(64) NOT NULL UNIQUE,
 name VARCHAR(100) NOT NULL,
 created_ts BIGINT NOT NULL,
 updated_ts BIGINT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
CREATE TABLE role_permissions (
 role_id BIGINT NOT NULL,
 permission VARCHAR(64) NOT NULL,
 created_ts BIGINT NOT NULL,
 updated_ts BIGINT NOT NULL,
 PRIMARY KEY (role_id, permission),
 FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
CREATE TABLE user_roles (
 user_id BIGINT NOT NULL,
 role_id BIGINT NOT NULL,
 created_ts BIGINT NOT NULL,
 updated_ts BIGINT NOT NULL,
 PRIMARY KEY (user_id, role_id),
 FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
 FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
CREATE INDEX user_roles_role_idx ON user_roles(role_id);
CREATE TABLE access_tokens (
 id VARCHAR(64) PRIMARY KEY,
 user_id BIGINT NOT NULL,
 token_hash VARCHAR(64) NOT NULL UNIQUE,
 expires_ts BIGINT NOT NULL,
 revoked INTEGER NOT NULL DEFAULT 0 CHECK (revoked IN (0, 1)),
 created_ts BIGINT NOT NULL,
 updated_ts BIGINT NOT NULL,
 FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
CREATE INDEX access_tokens_user_idx ON access_tokens(user_id);
CREATE INDEX access_tokens_expiry_idx ON access_tokens(expires_ts);
CREATE TABLE files (
 id BIGINT PRIMARY KEY AUTO_INCREMENT,
 owner_id BIGINT NOT NULL,
 name VARCHAR(255) NOT NULL,
 path VARCHAR(255) NOT NULL UNIQUE,
 size BIGINT NOT NULL CHECK (size >= 0),
 created_ts BIGINT NOT NULL,
 updated_ts BIGINT NOT NULL,
 FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
CREATE INDEX files_owner_idx ON files(owner_id);
INSERT INTO roles(id, code, name, created_ts, updated_ts) VALUES (1, 'admin', 'Administrator', 0, 0);
INSERT INTO roles(id, code, name, created_ts, updated_ts) VALUES (2, 'member', 'Member', 0, 0);
INSERT INTO role_permissions(role_id, permission, created_ts, updated_ts) VALUES (1, '*', 0, 0);
INSERT INTO role_permissions(role_id, permission, created_ts, updated_ts) VALUES (2, 'rbac.context', 0, 0);
INSERT INTO role_permissions(role_id, permission, created_ts, updated_ts) VALUES (2, 'files.create', 0, 0);
INSERT INTO role_permissions(role_id, permission, created_ts, updated_ts) VALUES (2, 'files.read', 0, 0);
INSERT INTO role_permissions(role_id, permission, created_ts, updated_ts) VALUES (2, 'files.delete', 0, 0);
