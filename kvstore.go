package kvstore

import (
	"os"

	badger "github.com/dgraph-io/badger/v4"
)

var KvStore *badger.DB = nil

func Open(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		os.Mkdir(path, 0755)
	}
	var err error
	KvStore, err = badger.Open(badger.DefaultOptions(path))
	if err != nil {
		return err
	}
	return nil
}

func Close() error {
	if KvStore != nil {
		return KvStore.Close()
	}
	return nil
}

func Get(key string) ([]byte, error) {
	if KvStore == nil {
		return nil, ErrNotOpen
	}

	var val []byte
	err := KvStore.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(key))
		if err != nil {
			return err
		}
		val, err = item.ValueCopy(nil)
		return err
	})

	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, ErrKeyNotFound
		}
		return nil, err
	}
	return val, nil
}

func Set(key string, value []byte) error {
	if KvStore == nil {
		return ErrNotOpen
	}

	return KvStore.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte(key), value)
	})
}

func Delete(key string) error {
	if KvStore == nil {
		return ErrNotOpen
	}

	return KvStore.Update(func(txn *badger.Txn) error {
		return txn.Delete([]byte(key))
	})
}
