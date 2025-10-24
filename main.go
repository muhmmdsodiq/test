// package main

// import (
// 	"context"
// 	"crypto/sha1"
// 	"encoding/hex"
// 	"encoding/json"
// 	"fmt"
// 	"log"

// 	"github.com/go-redis/redis/v8"
// 	"github.com/gofiber/fiber/v2"
// )

// var ctx = context.Background()

// type User struct {
// 	RealName string `json:"realname"`
// 	Email    string `json:"email"`
// 	Password string `json:"password"`
// }

// func sha1Hash(s string) string {
// 	hash := sha1.New()
// 	hash.Write([]byte(s))
// 	return hex.EncodeToString(hash.Sum(nil))
// }

// func main() {
// 	app := fiber.New()

// 	rdb := redis.NewClient(&redis.Options{
// 		Addr: "localhost:6379",
// 	})

// 	// Endpoint untuk register
// 	app.Post("/register", func(c *fiber.Ctx) error {
// 		var body struct {
// 			Username string `json:"username"`
// 			RealName string `json:"realname"`
// 			Email    string `json:"email"`
// 			Password string `json:"password"`
// 		}

// 		if err := c.BodyParser(&body); err != nil {
// 			return c.Status(400).JSON(fiber.Map{"error": "Invalid body"})
// 		}

// 		key := fmt.Sprintf("login_%s", body.Username)

// 		// Cek apakah username sudah ada
// 		exists, _ := rdb.Exists(ctx, key).Result()
// 		if exists > 0 {
// 			return c.Status(400).JSON(fiber.Map{"error": "Username already exists"})
// 		}

// 		user := User{
// 			RealName: body.RealName,
// 			Email:    body.Email,
// 			Password: sha1Hash(body.Password),
// 		}

// 		jsonData, _ := json.Marshal(user)
// 		err := rdb.Set(ctx, key, jsonData, 0).Err()
// 		if err != nil {
// 			return c.Status(500).JSON(fiber.Map{"error": "Failed to save to Redis"})
// 		}

// 		return c.JSON(fiber.Map{"message": "User registered successfully"})
// 	})

// 	// Endpoint untuk login
// 	app.Post("/login", func(c *fiber.Ctx) error {
// 		var body struct {
// 			Username string `json:"username"`
// 			Password string `json:"password"`
// 		}

// 		if err := c.BodyParser(&body); err != nil {
// 			return c.Status(400).JSON(fiber.Map{"error": "Invalid body"})
// 		}

// 		key := fmt.Sprintf("login_%s", body.Username)
// 		data, err := rdb.Get(ctx, key).Result()
// 		if err == redis.Nil {
// 			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
// 		} else if err != nil {
// 			return c.Status(500).JSON(fiber.Map{"error": "Redis error"})
// 		}

// 		var user User
// 		json.Unmarshal([]byte(data), &user)

// 		if user.Password != sha1Hash(body.Password) {
// 			return c.Status(401).JSON(fiber.Map{"error": "Invalid password"})
// 		}

// 		return c.JSON(fiber.Map{
// 			"message":  "Login successful",
// 			"realname": user.RealName,
// 			"email":    user.Email,
// 		})
// 	})

// 	app.Get("/", func(c *fiber.Ctx) error {

// 		return c.SendString("Welcome")
// 	})

// 	log.Fatal(app.Listen(":3000"))
// }


// package main

// import (
// 	"fmt"
// 	"time"
// )

// func worker(ch chan int) {
// 	for val := range ch {
// 		fmt.Println("Received:", val)
// 	}
// }

// func main() {
// 	ch := make(chan int)
// 	go worker(ch)

// 	for i := 0; i < 3; i++ {
// 		ch <- i
// 	}
// 	close(ch)
// 	time.Sleep(time.Second)
// }

package main

// (Kode ini tidak akan bisa dikompilasi)

type Reader interface {
	Read(p []byte) (n int, err error)
}

type File struct{}

func (f *File) Read(p []byte) (n int, err error) {
	return 0, nil
}

func main() {
	var r Reader
	var f File
	r = f // Baris ini akan menyebabkan error kompilasi
}