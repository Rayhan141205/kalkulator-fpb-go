package main

import (
	"fmt"
	"html/template"
	"net/http"
	"time"
)

type Result struct {
	Show     bool
	A        int
	B        int
	GCD      int
	TimeIter string
	TimeRec  string
}

func gcdIterative(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func gcdRecursive(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	if b == 0 {
		return a
	}
	return gcdRecursive(b, a%b)
}

func handler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Error", 500)
		return
	}

	data := Result{Show: false}

	if r.Method == http.MethodPost {
		r.ParseForm()
		var a, b int
		fmt.Sscan(r.FormValue("a"), &a)
		fmt.Sscan(r.FormValue("b"), &b)

		loopBase := 10_000_000
		loopIter := loopBase
		loopRec := loopBase

		if a > 1_000_000 || b > 1_000_000 {
			loopRec = 15_000_000
		} else {
			loopIter = 15_000_000
		}

		startI := time.Now()
		for i := 0; i < loopIter; i++ {
			gcdIterative(a, b)
		}
		durI := time.Since(startI).Seconds()

		startR := time.Now()
		for i := 0; i < loopRec; i++ {
			gcdRecursive(a, b)
		}
		durR := time.Since(startR).Seconds()

		data.Show = true
		data.A = a
		data.B = b
		data.GCD = gcdIterative(a, b)
		data.TimeIter = fmt.Sprintf("%.12f", durI)
		data.TimeRec = fmt.Sprintf("%.12f", durR)
	}

	tmpl.Execute(w, data)
}

func main() {
	http.HandleFunc("/", handler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}