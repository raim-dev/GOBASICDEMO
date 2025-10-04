# Go Basic Demo – First Steps in Learning Go

Welcome! This repository is a hands-on playground to learn the basics of Go (Golang) through small, focused examples and a few bigger demos. If you’re taking your first steps in Go, start here.

## What you’ll learn first
These are the foundational topics to focus on, with matching folders you can open and run:
- Variables and Types: Variables/, DataTypes/
- Operators and Control Flow: Operators/, IfElse/, Switch/, Loops/
- Functions and Defer: Functions/, Defer/
- Pointers and Structs (data modeling): Pointers/, Structs/
- Methods and Interfaces (behavior and abstractions): Methods/, Interfaces/
- Maps and JSON (common data handling): Maps/, JSON/marshal, JSON/unmarshal
- Concurrency basics (goroutines, channels, sync): Concurrence/
- HTTP basics and simple HTML serving: HTTP/, HTML/

Once you’re comfortable with the above, explore the small apps:
- CrudOperations/ – a simple REST API for user CRUD using Gorilla Mux and SQLite
- AppCLI/ – a small command-line app
- DATABASE/ – SQLite usage examples
- AutomationTest/ – example tests and Go testing structure

## Prerequisites
- Go installed (1.20+ recommended): https://go.dev/dl/
- A terminal and a code editor (VS Code, GoLand, Vim, etc.)

Check Go is installed:
- go version

## How to run a simple example
Pick any folder with a main.go and run:
- cd PATH/TO/FOLDER
- go run .

Examples:
1) Run a basic HTTP example
- cd HTTP
- go run .

2) Run a simple data types example
- cd DataTypes
- go run .

## How to run the CRUD API (first small project)
This is a good “first project” to see packages, routing, and basic persistence.

Steps:
- cd CrudOperations
- go run .

What it does:
- Starts a server on :8080
- Provides endpoints:
  - POST   /users
  - GET    /users
  - GET    /users/{id}
  - PUT    /users/{id}
  - DELETE /users/{id}

Tip: Use curl or a REST client to try it out:
- curl -X GET http://localhost:8080/users

## Running tests (when present)
Some folders include tests (e.g., AutomationTest/introduction and AdvanceTest).
Run tests from inside a module folder:
- cd AutomationTest/introduction
- go test ./...

## Suggested first learning path (1–2 hours)
1) Variables/, DataTypes/
2) IfElse/, Loops/, Switch/
3) Functions/, Defer/
4) Pointers/, Structs/, Methods/
5) Interfaces/
6) Maps/, JSON/
7) Concurrence/ (goroutines, channels)
8) Try the CrudOperations/ API

## Notes
- Each top-level folder is a small, focused example. Open the code, read it, then run it.
- Some folders are Go modules (they contain a go.mod). You can run them independently.
- The goal is to learn Go by doing—iterate quickly, break things, and rerun.

Happy coding!