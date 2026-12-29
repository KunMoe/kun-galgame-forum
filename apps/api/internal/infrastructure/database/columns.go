package database

import (
	"reflect"
	"strings"
	"sync"
)

var columnLists sync.Map

type columnKey struct {
	row   reflect.Type
	alias string
}

// Columns lists the columns of T's db tags under a table alias. A list composed
// at run time names them instead of selecting t.*: migrations run while the old
// build still serves, and a column it does not know fails every row it reads.
func Columns[T any](alias string) string {
	key := columnKey{reflect.TypeFor[T](), alias}
	if list, ok := columnLists.Load(key); ok {
		return list.(string)
	}
	var names []string
	for f := range key.row.Fields() {
		tag, ok := f.Tag.Lookup("db")
		if !ok {
			panic("database.Columns: " + key.row.String() + "." + f.Name + " has no db tag")
		}
		names = append(names, alias+`."`+tag+`"`)
	}
	list := strings.Join(names, ", ")
	columnLists.Store(key, list)
	return list
}
