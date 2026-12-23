package e2rest

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/e2u/e2util/e2crypto"
	"github.com/e2u/e2util/e2test"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func TestMain(m *testing.M) {
	var err error
	db, err = gorm.Open(postgres.Open("host=pgsql-dev port=5432 user=pgsql password=123456 dbname=e2util_dev sslmode=disable TimeZone=UTC application_name=e2util"))
	if err != nil {
		fmt.Println("postgres not available, skipping e2rest tests:", err)
		os.Exit(0)
	}
	if err := db.AutoMigrate(&Table{}); err != nil {
		fmt.Println("automigrate failed:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

type Table struct {
	Id        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Name      string
	Age       int
}

func (t *Table) TableName() string {
	return "table_001"
}

func Test_01(t *testing.T) {
	name := e2test.RandomWord()
	age, err := e2crypto.RandomNumber[int](15, 40)
	if err != nil {
		t.Fatalf("random age error: %v", err)
	}
	t1 := &Table{
		Name: name,
		Age:  age,
	}
	t.Run("create", func(t *testing.T) {
		r, err := Create(db, t1)
		if err != nil {
			t.Fatal(err)
		}
		if r.Name != name {
			t.Fatal("name not match")
		}
		t.Log(r)
	})

	t.Run("update", func(t *testing.T) {
		updateName := e2test.RandomWord()
		updateAge, err := e2crypto.RandomNumber[int](15, 40)
		if err != nil {
			t.Fatalf("random update age error: %v", err)
		}
		t1.Name = updateName
		t1.Age = updateAge
		r, err := Update(db, t1)
		if err != nil {
			t.Fatal(err)
		}
		if r.Name != updateName {
			t.Fatal("name not match")
		}
		t.Log(r)
	})
}
