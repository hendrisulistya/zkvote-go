# Database Configuration Guide

ZK Vote supports multiple SQL databases through a unified interface. You can use SQLite (default), PostgreSQL, or MySQL without changing any application code.

## Supported Databases

- **SQLite** (default) - Embedded, zero-configuration
- **PostgreSQL** - Production-ready, ACID compliant
- **MySQL/MariaDB** - Widely supported, high performance

## Configuration

### SQLite (Default)

No additional setup required. Data is stored in a local file.

```bash
# CLI automatically uses SQLite
./zkvote election create --title "My Election" --candidates "A,B,C"

# Data stored in: ./data/zkvote.db
```

**Connection String:**
```
file:./data/zkvote.db?cache=shared&mode=rwc
```

### PostgreSQL

#### 1. Install PostgreSQL

```bash
# macOS
brew install postgresql
brew services start postgresql

# Ubuntu/Debian
sudo apt-get install postgresql
sudo systemctl start postgresql

# Create database
createdb zkvote
```

#### 2. Configure Connection

**Environment Variable:**
```bash
export ZKVOTE_DB_DRIVER=postgres
export ZKVOTE_DB_DSN="host=localhost port=5432 user=postgres password=yourpassword dbname=zkvote sslmode=disable"
```

**Connection String Format:**
```
host=localhost port=5432 user=username password=password dbname=zkvote sslmode=disable
```

#### 3. Run Application

```bash
./zkvote server start --db-driver postgres --db-dsn "$ZKVOTE_DB_DSN"
```

### MySQL/MariaDB

#### 1. Install MySQL

```bash
# macOS
brew install mysql
brew services start mysql

# Ubuntu/Debian
sudo apt-get install mysql-server
sudo systemctl start mysql

# Create database
mysql -u root -p
CREATE DATABASE zkvote;
CREATE USER 'zkvote'@'localhost' IDENTIFIED BY 'yourpassword';
GRANT ALL PRIVILEGES ON zkvote.* TO 'zkvote'@'localhost';
FLUSH PRIVILEGES;
```

#### 2. Configure Connection

**Environment Variable:**
```bash
export ZKVOTE_DB_DRIVER=mysql
export ZKVOTE_DB_DSN="zkvote:yourpassword@tcp(localhost:3306)/zkvote?parseTime=true"
```

**Connection String Format:**
```
username:password@tcp(host:port)/database?parseTime=true
```

#### 3. Run Application

```bash
./zkvote server start --db-driver mysql --db-dsn "$ZKVOTE_DB_DSN"
```

## CLI Usage

### With SQLite (Default)

```bash
# No flags needed
./zkvote election create --title "Election" --candidates "A,B,C"
```

### With PostgreSQL

```bash
./zkvote election create \
  --db-driver postgres \
  --db-dsn "host=localhost port=5432 user=postgres dbname=zkvote sslmode=disable" \
  --title "Election" \
  --candidates "A,B,C"
```

### With MySQL

```bash
./zkvote election create \
  --db-driver mysql \
  --db-dsn "user:pass@tcp(localhost:3306)/zkvote?parseTime=true" \
  --title "Election" \
  --candidates "A,B,C"
```

## Server Configuration

### Configuration File

Create `config.yaml`:

```yaml
database:
  driver: postgres  # or mysql, sqlite
  dsn: "host=localhost port=5432 user=postgres dbname=zkvote sslmode=disable"

server:
  port: 8080
  host: "0.0.0.0"
```

### Environment Variables

```bash
# Database
export ZKVOTE_DB_DRIVER=postgres
export ZKVOTE_DB_DSN="host=localhost port=5432 user=postgres dbname=zkvote sslmode=disable"

# Server
export ZKVOTE_SERVER_PORT=8080
export ZKVOTE_SERVER_HOST=0.0.0.0
```

## Docker Deployment

### Docker Compose with PostgreSQL

```yaml
version: '3.8'

services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_DB: zkvote
      POSTGRES_USER: zkvote
      POSTGRES_PASSWORD: secure_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

  zkvote:
    build: .
    environment:
      ZKVOTE_DB_DRIVER: postgres
      ZKVOTE_DB_DSN: "host=postgres port=5432 user=zkvote password=secure_password dbname=zkvote sslmode=disable"
    ports:
      - "8080:8080"
    depends_on:
      - postgres

volumes:
  postgres_data:
```

### Docker Compose with MySQL

```yaml
version: '3.8'

services:
  mysql:
    image: mysql:8
    environment:
      MYSQL_DATABASE: zkvote
      MYSQL_USER: zkvote
      MYSQL_PASSWORD: secure_password
      MYSQL_ROOT_PASSWORD: root_password
    volumes:
      - mysql_data:/var/lib/mysql
    ports:
      - "3306:3306"

  zkvote:
    build: .
    environment:
      ZKVOTE_DB_DRIVER: mysql
      ZKVOTE_DB_DSN: "zkvote:secure_password@tcp(mysql:3306)/zkvote?parseTime=true"
    ports:
      - "8080:8080"
    depends_on:
      - mysql

volumes:
  mysql_data:
```

## Schema Management

### Automatic Migration

The application automatically creates tables on first run:

```bash
./zkvote server start
# Tables created automatically
```

### Manual Migration

```bash
# SQLite
sqlite3 data/zkvote.db < internal/storage/schema.sql

# PostgreSQL
psql -U postgres -d zkvote -f internal/storage/schema.sql

# MySQL
mysql -u zkvote -p zkvote < internal/storage/schema.sql
```

## Performance Tuning

### SQLite

```go
// Connection string with optimizations
file:./data/zkvote.db?cache=shared&mode=rwc&_journal_mode=WAL&_busy_timeout=5000
```

### PostgreSQL

```sql
-- Optimize for voting workload
ALTER TABLE votes SET (autovacuum_vacuum_scale_factor = 0.01);
CREATE INDEX CONCURRENTLY idx_votes_election_timestamp ON votes(election_id, timestamp);
```

### MySQL

```sql
-- Use InnoDB engine
ALTER TABLE votes ENGINE=InnoDB;

-- Optimize buffer pool
SET GLOBAL innodb_buffer_pool_size = 1073741824; -- 1GB
```

## Backup and Recovery

### SQLite

```bash
# Backup
sqlite3 data/zkvote.db ".backup data/zkvote_backup.db"

# Restore
cp data/zkvote_backup.db data/zkvote.db
```

### PostgreSQL

```bash
# Backup
pg_dump -U postgres zkvote > zkvote_backup.sql

# Restore
psql -U postgres zkvote < zkvote_backup.sql
```

### MySQL

```bash
# Backup
mysqldump -u zkvote -p zkvote > zkvote_backup.sql

# Restore
mysql -u zkvote -p zkvote < zkvote_backup.sql
```

## Troubleshooting

### Connection Issues

```bash
# Test PostgreSQL connection
psql -h localhost -U postgres -d zkvote

# Test MySQL connection
mysql -h localhost -u zkvote -p zkvote
```

### Permission Issues

```sql
-- PostgreSQL
GRANT ALL PRIVILEGES ON DATABASE zkvote TO zkvote_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO zkvote_user;

-- MySQL
GRANT ALL PRIVILEGES ON zkvote.* TO 'zkvote'@'%';
FLUSH PRIVILEGES;
```

### Migration Issues

```bash
# Check schema version
sqlite3 data/zkvote.db "SELECT * FROM schema_metadata;"

# Reset database (WARNING: deletes all data)
rm data/zkvote.db  # SQLite
dropdb zkvote && createdb zkvote  # PostgreSQL
mysql -e "DROP DATABASE zkvote; CREATE DATABASE zkvote;"  # MySQL
```

## Production Recommendations

1. **Use PostgreSQL or MySQL** for production (not SQLite)
2. **Enable SSL/TLS** for database connections
3. **Use connection pooling** (built-in with database/sql)
4. **Regular backups** (automated with cron/systemd)
5. **Monitor performance** (pg_stat_statements, slow query log)
6. **Use read replicas** for high-traffic elections
7. **Implement proper indexing** for large datasets

## Database Comparison

| Feature | SQLite | PostgreSQL | MySQL |
|---------|--------|------------|-------|
| Setup | None | Medium | Medium |
| Performance | Good | Excellent | Excellent |
| Concurrency | Limited | Excellent | Good |
| ACID | Yes | Yes | Yes |
| Replication | No | Yes | Yes |
| Max Size | 281 TB | Unlimited | 64 TB |
| Use Case | Development | Production | Production |

## Next Steps

- Set up your preferred database
- Configure connection string
- Run the application
- Monitor performance
- Set up backups
