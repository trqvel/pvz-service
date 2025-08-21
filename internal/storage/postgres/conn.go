package postgres

import (
	"context"
	"database/sql"
	"runtime"
	"time"

	_ "github.com/lib/pq"
)

// Config описывает строки подключения к master / replica.
type Config struct {
	WriteDSN string
	ReadDSN  string
}

type DB struct {
	write *sql.DB
	read  *sql.DB
}

// New инициализирует клиент Postgres и проверяет соединения.
func New(cfg Config) (*DB, error) {
	write, err := sql.Open("postgres", cfg.WriteDSN)
	if err != nil {
		return nil, err
	}
	write.SetConnMaxLifetime(30 * time.Minute)
	cpus := runtime.NumCPU()
	write.SetMaxIdleConns(cpus)
	write.SetMaxOpenConns(cpus * 2)

	if err = write.Ping(); err != nil {
		return nil, err
	}

	var read *sql.DB
	if cfg.ReadDSN != "" {
		read, err = sql.Open("postgres", cfg.ReadDSN)
		if err != nil {
			return nil, err
		}
		if err = read.Ping(); err != nil {
			return nil, err
		}
		read.SetConnMaxLifetime(30 * time.Minute)
		read.SetMaxIdleConns(cpus)
		read.SetMaxOpenConns(cpus * 2)
	} else {
		read = write
	}

	return &DB{write: write, read: read}, nil
}

// Close закрывает все подключения.
func (d *DB) Close() error {
	if err := d.write.Close(); err != nil {
		return err
	}
	if d.read != d.write {
		return d.read.Close()
	}
	return nil
}

// RW возвращает соединение master.
func (d *DB) RW() *sql.DB { return d.write }

// RO возвращает соединение replica (или master, если replica не сконфигурирована).
func (d *DB) RO() *sql.DB { return d.read }

// TxExec выполняет fn внутри транзакции master.
func (d *DB) TxExec(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := d.write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
