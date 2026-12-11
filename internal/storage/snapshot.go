package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Snapshot records one immutable response body. Latest pointers may move, but
// objects under objects/ are content addressed and never overwritten.
type Snapshot struct {
	ID              string          `json:"id"`
	Key             string          `json:"key"`
	Source          string          `json:"source"`
	URL             string          `json:"url"`
	RetrievedAt     time.Time       `json:"retrievedAt"`
	SourceUpdatedAt string          `json:"sourceUpdatedAt,omitempty"`
	HTTPStatus      int             `json:"httpStatus"`
	RecordCount     int64           `json:"recordCount"`
	MatchingRecords *int64          `json:"matchingRecords,omitempty"`
	ParserVersion   string          `json:"parserVersion"`
	Payload         json.RawMessage `json:"-"`
	Status          string          `json:"status"`
}

type Store interface {
	Save(Snapshot) (Snapshot, error)
	Latest(key string) (Snapshot, error)
	ByID(id string) (Snapshot, error)
	ListLatest() ([]Snapshot, error)
}

type FileStore struct{ root string }
type latestPointer struct{ Snapshot }

func NewFileStore(root string) (*FileStore, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errors.New("snapshot directory is required")
	}
	if err := os.MkdirAll(filepath.Join(root, "objects"), 0o700); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, "latest"), 0o700); err != nil {
		return nil, err
	}
	return &FileStore{root: root}, nil
}

func (s *FileStore) Save(snapshot Snapshot) (Snapshot, error) {
	if len(snapshot.Payload) == 0 {
		return Snapshot{}, errors.New("snapshot payload is empty")
	}
	hash := sha256.Sum256(snapshot.Payload)
	snapshot.ID = hex.EncodeToString(hash[:])
	if snapshot.RetrievedAt.IsZero() {
		snapshot.RetrievedAt = time.Now().UTC()
	}
	if err := writeImmutable(filepath.Join(s.root, "objects", snapshot.ID+".blob"), snapshot.Payload); err != nil {
		return Snapshot{}, err
	}
	keyHash := sha256.Sum256([]byte(snapshot.Key))
	if err := writeAtomic(filepath.Join(s.root, "latest", hex.EncodeToString(keyHash[:])+".json"), latestPointer{Snapshot: snapshot}); err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func (s *FileStore) Latest(key string) (Snapshot, error) {
	keyHash := sha256.Sum256([]byte(key))
	var pointer latestPointer
	if err := readJSON(filepath.Join(s.root, "latest", hex.EncodeToString(keyHash[:])+".json"), &pointer); err != nil {
		return Snapshot{}, err
	}
	payload, err := s.ByID(pointer.ID)
	if err != nil {
		return Snapshot{}, err
	}
	pointer.Payload = payload.Payload
	return pointer.Snapshot, nil
}

func (s *FileStore) ByID(id string) (Snapshot, error) {
	if len(id) != 64 {
		return Snapshot{}, errors.New("invalid snapshot id")
	}
	if _, err := hex.DecodeString(id); err != nil {
		return Snapshot{}, errors.New("invalid snapshot id")
	}
	payload, err := os.ReadFile(filepath.Join(s.root, "objects", id+".blob"))
	if err != nil {
		return Snapshot{}, err
	}
	hash := sha256.Sum256(payload)
	if hex.EncodeToString(hash[:]) != id {
		return Snapshot{}, errors.New("snapshot content hash mismatch")
	}
	return Snapshot{ID: id, Payload: payload}, nil
}

func (s *FileStore) ListLatest() ([]Snapshot, error) {
	files, err := filepath.Glob(filepath.Join(s.root, "latest", "*.json"))
	if err != nil {
		return nil, err
	}
	out := make([]Snapshot, 0, len(files))
	for _, file := range files {
		var pointer latestPointer
		if err := readJSON(file, &pointer); err != nil {
			continue
		}
		snapshot, err := s.ByID(pointer.ID)
		if err != nil {
			continue
		}
		pointer.Payload = snapshot.Payload
		out = append(out, pointer.Snapshot)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RetrievedAt.After(out[j].RetrievedAt) })
	return out, nil
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func writeImmutable(path string, payload []byte) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".snapshot-*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if err = file.Chmod(0o600); err != nil {
		file.Close()
		return err
	}
	if _, err = file.Write(payload); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	if err = os.Link(name, path); err != nil {
		if os.IsExist(err) {
			return nil
		}
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func writeAtomic(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".snapshot-*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if err = file.Chmod(0o600); err != nil {
		file.Close()
		return err
	}
	if _, err = file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
