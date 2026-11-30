package database

import (
	"context"
	"testing"

	"github.com/slice-soft/ss-keel-core/core/httpx"
	"gorm.io/gorm"
)

func seedUsers(t *testing.T, repo *GormRepository[repoUser, int], names ...string) {
	t.Helper()
	for i, n := range names {
		if err := repo.Create(context.Background(), &repoUser{ID: i + 1, Name: n}); err != nil {
			t.Fatal(err)
		}
	}
}

func names(p httpx.Page[repoUser]) []string {
	out := []string{}
	for _, u := range p.Data {
		out = append(out, u.Name)
	}
	return out
}

func TestFindPage_FilterOrderAndTotal(t *testing.T) {
	repo := NewGormRepository[repoUser, int](newRepositoryDB(t))
	seedUsers(t, repo, "abe", "bob", "ada", "ana", "zoe") // id order differs from name order

	startsWithA := func(db *gorm.DB) *gorm.DB { return db.Where("name LIKE ?", "a%") }
	byNameDesc := func(db *gorm.DB) *gorm.DB { return db.Order("name DESC") }

	page, err := repo.FindPage(context.Background(), httpx.PageQuery{Page: 1, Limit: 2}, startsWithA, byNameDesc)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || len(page.Data) != 2 || names(page)[0] != "ana" || names(page)[1] != "ada" {
		t.Fatalf("page 1 = total %d %v; the scope's ORDER BY must come first", page.Total, names(page))
	}
	page, _ = repo.FindPage(context.Background(), httpx.PageQuery{Page: 2, Limit: 2}, startsWithA, byNameDesc)
	if len(page.Data) != 1 || names(page)[0] != "abe" {
		t.Fatalf("page 2 = %v", names(page))
	}
}

func TestFindAll_OrdersByPrimaryKeyAndNormalizes(t *testing.T) {
	repo := NewGormRepository[repoUser, int](newRepositoryDB(t))
	seedUsers(t, repo, "c", "a", "b")

	page, err := repo.FindAll(context.Background(), httpx.PageQuery{Page: 0, Limit: 0})
	if err != nil {
		t.Fatal(err)
	}
	if page.Page != 1 || page.Limit != 20 || len(page.Data) != 3 || names(page)[0] != "c" {
		t.Fatalf("page = %+v %v", page, names(page))
	}
	page, _ = repo.FindAll(context.Background(), httpx.PageQuery{Page: 1, Limit: 500})
	if page.Limit != 100 {
		t.Fatalf("limit not capped: %d", page.Limit)
	}
}

func TestFindPage_EmptyIsNotNull(t *testing.T) {
	repo := NewGormRepository[repoUser, int](newRepositoryDB(t))
	page, err := repo.FindAll(context.Background(), httpx.PageQuery{Page: 1, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Data == nil {
		t.Fatal("empty page must be [] not null")
	}
}
