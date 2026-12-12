# What it does:  Tells make that test, cover, and lint are command names, not actual files on your hard drive.
# Why it matters: By default, make looks for a file matching the target name (e.g., a file named test). If you ever created a folder or file named test, make test would say "test is up to date" and refuse to run your tests. .PHONY prevents that bug.

.PHONY: test cover lint

# Runs your test suite when you type make test.
# • go test: Go's built-in test runner. It automatically finds and executes every file ending in _test.go.
# • -v (Verbose): Prints the name and pass/fail status of every individual test function, rather than only showing a summary at the end.
# • -race (Race Detector): Compiles your code with instrumentation that catches data races (bugs where two goroutines access the same variable simultaneously without proper locking). Essential for concurrency and singleton patterns.
# • ./...: A Go wildcard meaning "the current directory and every nested subfolder inside it."

test:
	go test -v -race ./...

# Measures how much of your code is actually exercised by your tests when you type make cover.
# • -coverprofile=coverage.out: Runs all tests and saves line-by-line coverage statistics into a file named coverage.out. (Tip: Add coverage.out to your .gitignore so you don't commit it to GitHub.)
# • &&: Means "if the first command succeeds, immediately run the second command."
# • go tool cover -func=coverage.out: Reads that generated file and prints a clean percentage breakdown in your terminal for every function in your project. (Bonus: You can also run go tool cover -html=coverage.out to view color-coded coverage in your web browser.)

cover:
	go test -race -coverprofile=coverage.out ./... && go tool cover -func=coverage.out

# Checks your code for style issues, subtle bugs, and anti-patterns when you type make lint.
# • golangci-lint: A popular third-party Go tool that bundles dozens of static code analyzers (linters) into one fast command. Unlike go test and go tool cover (which come built into Go), you install golangci-lint separately.
# • run ./...: Scans every .go file across your entire repository.

lint:
	golangci-lint run ./...