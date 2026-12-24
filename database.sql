CREATE DATABASE IF NOT EXISTS db_uptime_monitor;
USE db_uptime_monitor;

CREATE TABLE IF NOT EXISTS monitors (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nama VARCHAR(100) NOT NULL,
    url VARCHAR(255) NOT NULL,
    interval_detik INT NOT NULL DEFAULT 30,
    is_active TINYINT(1) NOT NULL DEFAULT 1,
    status_terakhir VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    http_code INT NOT NULL DEFAULT 0,
    response_time_ms INT NOT NULL DEFAULT 0,
    last_checked_at DATETIME NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS check_logs (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    monitor_id INT NOT NULL,
    status VARCHAR(10) NOT NULL,
    http_code INT NOT NULL DEFAULT 0,
    response_time_ms INT NOT NULL DEFAULT 0,
    error_message VARCHAR(255) NULL,
    checked_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_monitor_checked (monitor_id, checked_at),
    CONSTRAINT fk_check_logs_monitor
        FOREIGN KEY (monitor_id) REFERENCES monitors(id)
        ON DELETE CASCADE
);

INSERT INTO monitors (nama, url, interval_detik) VALUES
('Portofolio Khoirul', 'https://khoirulumam12.github.io/portofolio', 30),
('BelajarPas', 'https://belajarpas-khoirulumam.netlify.app', 30),
('Sample REST API', 'https://jsonplaceholder.typicode.com/todos/1', 20);