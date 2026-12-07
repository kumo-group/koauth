package config

import "testing"

func TestDmDsn(t *testing.T) {
	config := Dm{GeneralDB: GeneralDB{
		Path:     "127.0.0.1",
		Port:     "5236",
		Dbname:   "KMA",
		Username: "SYSDBA",
		Password: "p@ss:word",
		Config:   "autoCommit=true",
	}}

	want := "dm://SYSDBA:p%40ss%3Aword@127.0.0.1:5236?schema=KMA&autoCommit=true"
	if got := config.Dsn(); got != want {
		t.Fatalf("Dm.Dsn() = %q, want %q", got, want)
	}
}

func TestKingbaseDsn(t *testing.T) {
	config := Kingbase{GeneralDB: GeneralDB{
		Path:     "127.0.0.1",
		Port:     "54321",
		Dbname:   "kma",
		Username: "system",
		Password: "p@ss:word",
		Config:   "sslmode=disable",
	}}

	want := "kingbase://system:p%40ss%3Aword@127.0.0.1:54321/kma?sslmode=disable"
	if got := config.Dsn(); got != want {
		t.Fatalf("Kingbase.Dsn() = %q, want %q", got, want)
	}
}
