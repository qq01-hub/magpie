package sqlitedb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sync"
)

// OpenReadOnly reads another app's database without creating files beside it
// A stopped WAL database needs immutable=1; a WAL without its shared index
// needs recovery in a private copy. A live WAL and rollback-journal databases
// keep SQLite's normal read locks. Close releases any private copy
func OpenReadOnly(path string) (*sql.DB, error) {
	const query = "mode=ro&_pragma=busy_timeout(3000)"
	var db *sql.DB
	var err error
	switch How(path) {
	case Immutable:
		db, err = sql.Open("sqlite", readOnlyURL(path, query+"&immutable=1"))
	case InPlace:
		db, err = sql.Open("sqlite", readOnlyURL(path, query))
	case Copied:
		dir, copyErr := os.MkdirTemp("", "magpie-sqlite-")
		if copyErr != nil {
			return nil, copyErr
		}
		copyPath := filepath.Join(dir, filepath.Base(path))
		if err = copyReadOnlyFile(path, copyPath); err == nil {
			err = copyReadOnlyFile(path+"-wal", copyPath+"-wal")
		}
		if err != nil {
			os.RemoveAll(dir)
			return nil, fmt.Errorf("copying %s to read it: %w", path, err)
		}
		// Recovery can write its index only in our copy; queries stay read-only
		connector := &readOnlyCopy{dir: dir, dsn: readOnlyURL(copyPath, "_pragma=busy_timeout(3000)&_pragma=query_only(1)")}
		db = sql.OpenDB(connector)
	}
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

const (
	InPlace   = "in place"
	Immutable = "immutable"
	Copied    = "copied"
)

// How reports how OpenReadOnly would open path now. Immutable and copied
// handles are snapshots; a caller caching one must reopen after source changes
func How(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return InPlace // let SQLite report the actual open error
	}
	var header [20]byte
	_, err = io.ReadFull(f, header[:])
	f.Close()
	if err != nil || string(header[:16]) != "SQLite format 3\x00" || header[18] != 2 || header[19] != 2 {
		return InPlace // immutable would ignore a rollback journal and its locks
	}
	wal, werr := os.Stat(path + "-wal")
	_, serr := os.Stat(path + "-shm")
	switch {
	case werr == nil && serr == nil:
		return InPlace
	case os.IsNotExist(werr), werr == nil && wal.Size() == 0 && os.IsNotExist(serr):
		return Immutable
	default:
		return Copied // an unreadable WAL must produce an error, not be ignored
	}
}

func readOnlyURL(path, query string) string {
	path = filepath.ToSlash(path)
	if len(path) >= 2 && path[1] == ':' {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path, RawQuery: query}).String()
}

// DB.Close closes a connector before connections still used by Rows return
// Defer removal until all connections close, including on Windows
type readOnlyCopy struct {
	sync.Mutex
	dsn, dir string
	users    int
	closed   bool
}

var readOnlyDriver = sync.OnceValue(func() driver.Driver {
	db, _ := sql.Open("sqlite", "")
	defer db.Close()
	return db.Driver()
})

func (c *readOnlyCopy) Driver() driver.Driver { return readOnlyDriver() }

func (c *readOnlyCopy) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.Lock()
	defer c.Unlock()
	if c.closed {
		return nil, fmt.Errorf("SQLite snapshot is closed")
	}
	conn, err := c.Driver().Open(c.dsn)
	if err != nil {
		return nil, err
	}
	sqliteConn, ok := conn.(readOnlyConnection)
	if !ok {
		conn.Close()
		return nil, fmt.Errorf("SQLite connection lacks its context and transaction interfaces")
	}
	c.users++
	return &readOnlyCopyConn{readOnlyConnection: sqliteConn, copy: c}, nil
}

func (c *readOnlyCopy) Close() error {
	c.Lock()
	defer c.Unlock()
	c.closed = true
	if c.users == 0 {
		return os.RemoveAll(c.dir)
	}
	return nil
}

// Keep the driver's optional interfaces when wrapping Close, so transactions,
// cancellation, validation and pool reuse behave as on a direct connection
type readOnlyConnection interface {
	driver.Conn
	driver.ConnBeginTx
	driver.ConnPrepareContext
	driver.ExecerContext
	driver.QueryerContext
	driver.Pinger
	driver.SessionResetter
	driver.Validator
}

type readOnlyCopyConn struct {
	readOnlyConnection
	copy *readOnlyCopy
}

func (c *readOnlyCopyConn) Close() error {
	err := c.readOnlyConnection.Close()
	c.copy.Lock()
	defer c.copy.Unlock()
	c.copy.users--
	if c.copy.closed && c.copy.users == 0 {
		if removeErr := os.RemoveAll(c.copy.dir); err == nil {
			err = removeErr
		}
	}
	return err
}

func copyReadOnlyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
