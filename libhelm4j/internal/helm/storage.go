package helm

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"reflect"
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

// sqlDrivers holds a [sharedSQL] for each connection string. Helm opens a
// connection pool for each driver that it creates and offers no way to close it, so
// a driver for each operation would use up the connections of the database.
var sqlDrivers sync.Map

type sharedSQL struct {
	mu     sync.Mutex
	driver *driver.SQL
}

// openSQL returns the driver for the releases of namespace in a database, or of
// every namespace if it is empty. A failed attempt is repeated on the next call.
func openSQL(connection, namespace string) (*driver.SQL, error) {
	entry, _ := sqlDrivers.LoadOrStore(connection, &sharedSQL{})
	shared := entry.(*sharedSQL)
	shared.mu.Lock()
	defer shared.mu.Unlock()
	if shared.driver == nil {
		opened, err := driver.NewSQL(connection, "")
		if err != nil {
			// The message of a URL error contains the URL, and so the password.
			if urlErr, ok := errors.AsType[*url.Error](err); ok {
				err = urlErr.Err
			}
			return nil, fmt.Errorf("open release database: %w", err)
		}
		shared.driver = opened
	}
	return inNamespace(shared.driver, namespace), nil
}

// inNamespace returns a copy of sql for another namespace, which uses the same
// connections. Helm keeps the namespace in a private field and offers no other way
// to change it.
func inNamespace(sql *driver.SQL, namespace string) *driver.SQL {
	copied := reflect.New(reflect.TypeFor[driver.SQL]())
	copied.Elem().Set(reflect.ValueOf(sql).Elem())
	field := copied.Elem().FieldByName("namespace")
	reflect.NewAt(field.Type(), field.Addr().UnsafePointer()).Elem().SetString(namespace)
	return copied.Interface().(*driver.SQL)
}
