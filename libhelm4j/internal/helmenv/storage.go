package helmenv

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"sync"

	"helm.sh/helm/v4/pkg/storage/driver"
)

const sqlDriver = "sql"

// Storage selects where Helm keeps the releases.
type Storage struct {
	// Driver has the values of the HELM_DRIVER environment variable.
	Driver string `json:"driver"`
	// SQLConnection is the connection string of the "sql" driver.
	SQLConnection string `json:"sqlConnection,omitempty"`
}

func storageFromEnv() *Storage {
	return &Storage{
		Driver:        os.Getenv("HELM_DRIVER"),
		SQLConnection: os.Getenv("HELM_DRIVER_SQL_CONNECTION_STRING"),
	}
}

// sqlDrivers holds a [sharedSQL] for each [sqlKey]. Helm opens a connection pool
// for each driver that it creates and offers no way to close it, so a driver for
// each operation would use up the connections of the database.
var sqlDrivers sync.Map

type sqlKey struct{ connection, namespace string }

type sharedSQL struct {
	mu     sync.Mutex
	driver *driver.SQL
}

// openSQL returns the driver for the releases of namespace in a database. A
// failed attempt is repeated on the next call.
func openSQL(connection, namespace string) (*driver.SQL, error) {
	entry, _ := sqlDrivers.LoadOrStore(sqlKey{connection, namespace}, &sharedSQL{})
	shared := entry.(*sharedSQL)
	shared.mu.Lock()
	defer shared.mu.Unlock()
	if shared.driver != nil {
		return shared.driver, nil
	}
	opened, err := driver.NewSQL(connection, namespace)
	if err != nil {
		// The message of a URL error contains the URL, and so the password.
		if urlErr, ok := errors.AsType[*url.Error](err); ok {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("open release database: %w", err)
	}
	shared.driver = opened
	return opened, nil
}
