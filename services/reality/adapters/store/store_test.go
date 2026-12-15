package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pokd/pokd/services/reality/domain"
)

func TestFileStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.json")
	fs, err := NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	obj := &domain.RealityObject{ID: "obj_x", Title: "persisted"}
	if err := fs.Put(domain.KindObjects, obj.ID, obj); err != nil {
		t.Fatal(err)
	}
	fs2, err := NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	var got domain.RealityObject
	ok, err := fs2.Get(domain.KindObjects, "obj_x", &got)
	if err != nil || !ok || got.Title != "persisted" {
		t.Fatalf("roundtrip ok=%v err=%v got=%+v", ok, err, got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("store file missing: %v", err)
	}
}

func TestMemStoreCRUD(t *testing.T) {
	st := NewMemStore()
	if err := st.Put(domain.KindObjects, "o1", &domain.RealityObject{ID: "o1", Title: "t"}); err != nil {
		t.Fatal(err)
	}
	var list []*domain.RealityObject
	if err := st.List(domain.KindObjects, &list); err != nil || len(list) != 1 {
		t.Fatalf("list %v %d", err, len(list))
	}
	if err := st.Delete(domain.KindObjects, "o1"); err != nil {
		t.Fatal(err)
	}
	var one domain.RealityObject
	ok, _ := st.Get(domain.KindObjects, "o1", &one)
	if ok {
		t.Fatalf("deleted record still present")
	}
}
