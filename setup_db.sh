#!/bin/bash
set -e

sudo apt-get update

sudo apt-get install -y mysql-server

sudo systemctl start mysql
sudo systemctl enable mysql

SQL_CREATE_DB="CREATE DATABASE IF NOT EXISTS chat_db;"
SQL_SET_PASS="ALTER USER 'root'@'localhost' IDENTIFIED WITH mysql_native_password BY 'password'; FLUSH PRIVILEGES;"
SQL_SET_PASS_FALLBACK="ALTER USER 'root'@'localhost' IDENTIFIED BY 'password'; FLUSH PRIVILEGES;"

if sudo mysql -e "SELECT 1" 2>/dev/null; then
    echo "Configuring MySQL using sudo (socket auth)..."
    sudo mysql -e "$SQL_CREATE_DB"
    if ! sudo mysql -e "$SQL_SET_PASS" 2>/dev/null; then
        sudo mysql -e "$SQL_SET_PASS_FALLBACK"
    fi
elif mysql -u root -ppassword -e "SELECT 1" 2>/dev/null; then
    echo "Configuring MySQL using existing password..."
    mysql -u root -ppassword -e "$SQL_CREATE_DB"
else
    echo "Error: Cannot connect to MySQL via sudo or with password 'password'."
    echo "Please ensure MySQL is running and you have root access."
    exit 1
fi

echo "Database setup complete."