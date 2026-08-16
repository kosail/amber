package main

// All fields are string because, though it the correct path would be using int, floats and string accordingly,
// it introduces an unnecessary overhead casting data when it will only be printed.

type ProcessInfo struct {
	PID     string
	Name    string
	CPU     string
	Mem     string
	Threads string
}
