package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

// User struct สำหรับเก็บข้อมูลจากตาราง users
type User struct {
	ID    int
	Name  string
	Email string
}

func main() {

	//************************ เชื่อม vscode กับ Posstgres ******************************
	connStr := "postgresql://postgres:1234@localhost:5432/postgres?sslmode=disable"

	conn, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ไม่สามารถเชื่อมต่อฐานข้อมูลได้: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	fmt.Println("--- เชื่อมต่อ PostgreSQL สำเร็จ! ---")

	if err := conn.Ping(context.Background()); err != nil {
		log.Fatalf("Ping ฐานข้อมูลล้มเหลว: %v", err)
	}
	fmt.Println("Ping ฐานข้อมูลสำเร็จ.")

	//*************************** สร้าง table หรือ ตาราง  *******************************
	createTableSQL := `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(50) NOT NULL,
			email VARCHAR(50) UNIQUE NOT NULL
		);
	`
	_, err = conn.Exec(context.Background(), createTableSQL)
	if err != nil {
		log.Fatalf("สร้างตารางล้มเหลว: %v", err)
	}
	fmt.Println("ตรวจสอบแล้วว่าตาราง 'users' มีอยู่จริง.")

	insertSQL := `INSERT INTO users (name, email) VALUES ($1, $2) ON CONFLICT (email) DO NOTHING;`

	//********************** CREATE ข้อมูล *************************** ตัวอย่างการ Insert ข้อมูล มันคือการ
	insertUsers := []struct {
		name  string
		email string
	}{
		{"Ball", "ball@example.com"},
		{"beam", "beam@example.com"},
		{"cat", "cat@example.com"},
		{"dog", "dog@example.com"},
		{"ant", "ant@example.com"},
		{"pig", "pig@example.com"},
		{"egg", "egg@example.com"},
		{"chicken", "chicken@example.com"},
		{"oreo", "oreo@example.com"},
	}
	for _, user := range insertUsers {
		_, err = conn.Exec(context.Background(), insertSQL, user.name, user.email)
		if err != nil {
			log.Printf("เพิ่มข้อมูล %s ล้มเหลว: %v\n", user.name, err)
		} else {
			fmt.Printf("เพิ่มข้อมูล %s แล้ว \n", user.name)
		}
	}

	//******************************* UPDATE *****************************************
	updateSQL := `UPDATE users SET name = $1 WHERE email = $2;`
	updateName := "oreo"
	updateEmail := "oreo@example.com"

	commandTag, err := conn.Exec(context.Background(), updateSQL, updateName, updateEmail)
	if err != nil {
		log.Fatalf("อัปเดตข้อมูลล้มเหลว: %v", err)
	}

	// ตรวจสอบจำนวนแถวที่ได้รับผลกระทบจากการอัปเดต
	if commandTag.RowsAffected() == 0 {
		fmt.Printf("ไม่พบข้อมูลที่มีอีเมล '%s' เพื่อทำการอัปเดต หรือข้อมูลไม่เปลี่ยนแปลง.\n", updateEmail)
	} else {
		fmt.Printf("อัปเดตข้อมูลสำเร็จ: %d แถวได้รับผลกระทบ.\n", commandTag.RowsAffected())
	}

	// //******************************* DELETE ข้อมูล *****************************************
	// fmt.Println("\n--- กำลังลบข้อมูล ---")
	// deleteSQL := `DELETE FROM users WHERE email = $1;`
	// emailToDelete := "oreo@example.com" // อีเมลของ user ที่ต้องการลบ

	// commandTagDelete, err := conn.Exec(context.Background(), deleteSQL, emailToDelete)
	// if err != nil {
	// 	log.Fatalf("ลบข้อมูลล้มเหลว: %t", err)
	// 

	// if commandTagDelete.RowsAffected() == 0 {
	// 	fmt.Printf("ไม่พบข้อมูลที่มีอีเมล '%s' เพื่อทำการลบ หรือข้อมูลไม่เปลี่ยนแปลง.\n", emailToDelete)
	// } else {
	// 	fmt.Printf("ลบข้อมูลสำเร็จ: %d แถวได้รับผลกระทบ.\n", commandTagDelete.RowsAffected())
	// }

	// fmt.Println("\nการดำเนินการทั้งหมดเสร็จสมบูรณ์.")

	//******************************* READ ข้อมูล *****************************************
	fmt.Println("\n--- กำลังอ่านข้อมูลจากตาราง 'users' ---")
	selectSQL := `SELECT id, name, email FROM users ORDER BY id ASC;`

	rows, err := conn.Query(context.Background(), selectSQL)
	if err != nil {
		log.Fatalf("เรียกดูข้อมูลล้มเหลว: %v", err)
	}
	defer rows.Close() // สำคัญมาก: ปิด rows เมื่อใช้งานเสร็จสิ้น

	var users []User // สร้าง slice เพื่อเก็บข้อมูล users ที่อ่านได้

	for rows.Next() { // วนลูปอ่านข้อมูลทีละแถว
		var user User // สร้าง struct user สำหรับเก็บข้อมูลในแต่ละแถว
		// สแกนข้อมูลจากแถวปัจจุบันเข้าสู่ตัวแปรใน struct user
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			log.Fatalf("สแกนข้อมูลล้มเหลว: %v", err)
		}
		users = append(users, user) // เพิ่ม user เข้าไปใน slice
	}

	// ตรวจสอบข้อผิดพลาดที่อาจเกิดขึ้นระหว่างการวนลูป (เช่น network error)
	if err := rows.Err(); err != nil {
		log.Fatalf("ข้อผิดพลาดระหว่างการวนลูปข้อมูล: %v", err)
	}

	if len(users) == 0 {
		fmt.Println("ไม่พบข้อมูลในตาราง 'users'.")
	} else {
		fmt.Println("ข้อมูลผู้ใช้:")
		for _, user := range users {
			fmt.Printf("ID: %d, Name: %s, Email: %s\n", user.ID, user.Name, user.Email)
		}
	}

	fmt.Println("\nการดำเนินการทั้งหมดเสร็จสมบูรณ์.")
}
