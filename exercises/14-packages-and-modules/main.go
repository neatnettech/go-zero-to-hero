// Exercise 14: Packages and Modules
//
// Learn: go mod, package organization, exports, init(), internal packages
//
// Go organizes code into packages and modules.
// A module = a collection of packages with a go.mod file.
// Exported names start with UPPERCASE. Unexported = lowercase.

package main

import "fmt"

// This exercise is more conceptual. Read and understand, then try the challenge.

// === KEY CONCEPTS ===
//
// 1. go.mod — defines the module path and dependencies
//    go mod init mymodule
//    go mod tidy  (adds missing, removes unused deps)
//
// 2. Package naming:
//    - Directory name = package name (by convention)
//    - One package per directory
//    - main package = executable, other packages = libraries
//
// 3. Exports:
//    - Uppercase first letter = EXPORTED (public)  → fmt.Println
//    - Lowercase first letter = unexported (private) → fmt.newPrinter
//
// 4. Import paths:
//    - Standard library: "fmt", "net/http"
//    - Your packages: "mymodule/pkg/utils"
//    - Third party: "github.com/gin-gonic/gin"
//
// 5. init() function:
//    - Runs automatically when a package is imported
//    - Each file can have its own init()
//    - Runs before main()
//    - Used for setup (DB connections, config loading)

// TODO 1: Understand exports
// What's exported vs unexported in this example?

type User struct {
	Name  string // exported
	Email string // exported
	age   int    // unexported — only accessible within this package
}

func NewUser(name, email string, age int) *User {
	return &User{Name: name, Email: email, age: age}
}

// init runs before main
func init() {
	fmt.Println("init() runs before main()!")
}

func main() {
	u := NewUser("Alice", "alice@example.com", 30)
	fmt.Println("User:", u.Name, u.Email)
	// fmt.Println(u.age)  // This works here because we're in the same package
	// But from another package, u.age would be a compile error!

	// === CHALLENGE ===
	// TODO 2: Create a simple multi-package project structure:
	//
	// myapp/
	// ├── go.mod
	// ├── main.go              (package main — imports and uses mathutil)
	// └── mathutil/
	//     └── mathutil.go      (package mathutil — exports Add, Multiply)
	//
	// Steps:
	// 1. mkdir -p myapp/mathutil
	// 2. cd myapp && go mod init myapp
	// 3. Create mathutil/mathutil.go with exported functions
	// 4. Import and use from main.go
	//
	// This is a hands-on exercise — create the files and run `go run .`

	fmt.Println("\nTry creating the multi-package project described above!")
	fmt.Println("Key commands:")
	fmt.Println("  go mod init <module-name>")
	fmt.Println("  go mod tidy")
	fmt.Println("  go run .")
	fmt.Println("  go build .")
}
