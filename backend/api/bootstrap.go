package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

// bootstrapAdmin creates the first local admin account without echoing its password.
func bootstrapAdmin() error {
	reader := bufio.NewReader(os.Stdin)
	name, err := prompt(reader, "Nama administrator: ")
	if err != nil {
		return err
	}
	email, err := prompt(reader, "Email administrator: ")
	if err != nil {
		return err
	}
	fmt.Print("Password (min. 8 karakter): ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("baca password: %w", err)
	}
	if len(password) < 8 || len(password) > 72 {
		return fmt.Errorf("password harus 8 sampai 72 byte")
	}
	fmt.Print("Ulangi password: ")
	confirmation, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("baca konfirmasi password: %w", err)
	}
	if string(password) != string(confirmation) {
		return fmt.Errorf("password tidak cocok")
	}
	hash, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("buat password hash: %w", err)
	}
	db, err := openDatabase()
	if err != nil {
		return fmt.Errorf("configure database: %w", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return fmt.Errorf("connect to MySQL: %w", err)
	}
	var existing int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users u JOIN roles r ON r.id=u.role_id
		WHERE r.name='administrator' AND u.password_hash <> 'DEMO_HASH_REPLACE_BEFORE_AUTH'`).Scan(&existing); err != nil {
		return fmt.Errorf("check existing administrator: %w", err)
	}
	if existing > 0 {
		return fmt.Errorf("administrator sudah ada; bootstrap hanya untuk instalasi awal")
	}
	result, err := db.Exec(`INSERT INTO users (role_id, full_name, email, password_hash)
		SELECT id, ?, ?, ? FROM roles WHERE name='administrator'`, name, email, string(hash))
	if err != nil {
		return fmt.Errorf("create administrator: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil || count != 1 {
		return fmt.Errorf("role administrator tidak ditemukan")
	}
	fmt.Println("Akun administrator berhasil dibuat.")
	return nil
}

func prompt(reader *bufio.Reader, label string) (string, error) {
	fmt.Print(label)
	value, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("nilai tidak boleh kosong")
	}
	return value, nil
}
