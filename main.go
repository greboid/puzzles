package main

import (
	"context"
	"embed"
	"flag"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/csmith/envflag/v2"
	"github.com/csmith/kowalski/v6"
	"github.com/csmith/slogflags"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

//go:embed static
var staticFS embed.FS
var staticFiles fs.FS

//go:embed templates
var templateFS embed.FS

var (
	wordList = flag.String("wordlist-dir", "/app/wordlists", "Path of the word list directory")
	words    []*kowalski.SpellChecker
)

//go:generate go run flags/flags.go

func main() {
	envflag.Parse()
	slogflags.Logger(slogflags.WithSetDefault(true))
	var err error
	staticFiles, err = GetEmbedOrOSFS("static", staticFS)
	if err != nil {
		slog.Error("Unable to get static folder", "error", err)
		os.Exit(1)
	}
	templates, err := template.ParseFS(templateFS, "templates/*.tpl", "templates/*.gohtml")
	if err != nil {
		slog.Error("Unable to load templates", "error", err)
		os.Exit(1)
	}
	slog.Info("Loading wordlist")
	words = loadWords(*wordList)
	router := mux.NewRouter()
	router.Use(handlers.ProxyHeaders)
	router.Use(handlers.CompressHandler)
	router.Use(handlers.CORS(
		handlers.AllowedHeaders([]string{"hx-current-url", "hx-request", "hx-target", "hx-trigger", "hx-trigger-name"}),
		handlers.AllowedMethods([]string{"GET", "OPTION", "POST"}),
		handlers.AllowedOrigins([]string{"https://puzzles.mdbot.uk"}),
	))
	router.Use(NewLoggingHandler(os.Stdout))
	router.HandleFunc("/anagram", multiplexHandlerWithContext(kowalski.MultiplexAnagram, templates)).Methods("GET")
	router.HandleFunc("/match", multiplexHandlerWithContext(kowalski.MultiplexMatch, templates)).Methods("GET")
	router.HandleFunc("/morse", multiplexHandler(kowalski.MultiplexFromMorse, templates)).Methods("GET")
	router.HandleFunc("/t9", multiplexHandler(kowalski.MultiplexFromT9, templates)).Methods("GET")
	router.HandleFunc("/rot", toolHandler(rotations, "", templates)).Methods("GET")
	router.HandleFunc("/nth", toolHandler(nthLetters, "sequence", templates)).Methods("GET")
	router.HandleFunc("/bases", toolHandler(convertBases, "from", templates)).Methods("GET")
	router.HandleFunc("/analyse", analyseHandler(templates)).Methods("GET")
	router.HandleFunc("/exifUpload", exifUpload(templates)).Methods("POST")
	router.HandleFunc("/flags", flagResult(templates)).Methods("GET")
	router.Path("/").Handler(http.RedirectHandler("https://puzzles.mdbot.uk", http.StatusPermanentRedirect))
	router.PathPrefix("/").Handler(NotFoundHandler(http.FileServer(http.FS(staticFiles)), staticFiles))
	slog.Info("Starting server")
	server := http.Server{
		Addr:    ":8080",
		Handler: router,
	}
	go func() {
		_ = server.ListenAndServe()
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, os.Kill)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Unable to shutdown", "error", err)
		os.Exit(1)
	}
	slog.Info("Finishing server")
}

func multiplexHandlerWithContext(function wordsFunctionWithContext, templates *template.Template) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, request *http.Request) {
		input := request.FormValue("input")
		success, results := getResultsWithContext(request.Context(), words, input, function)
		if !success {
			writer.WriteHeader(http.StatusBadRequest)
		} else {
			writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			writer.WriteHeader(http.StatusOK)
			_ = templates.ExecuteTemplate(writer, "wordlist.tpl", results)
		}
	}
}

func multiplexHandler(function wordsFunction, templates *template.Template) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, request *http.Request) {
		input := request.FormValue("input")
		success, results := getResults(words, input, function)
		if !success {
			writer.WriteHeader(http.StatusBadRequest)
		} else {
			writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			writer.WriteHeader(http.StatusOK)
			_ = templates.ExecuteTemplate(writer, "wordlist.tpl", results)
		}
	}
}

func toolHandler(function func(input, option string) (bool, map[string][]string), optionName string, templates *template.Template) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, request *http.Request) {
		input := request.FormValue("input")
		option := request.FormValue(optionName)
		if strings.TrimSpace(input) == "" || len(input) > 100 || len(option) > 100 {
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		success, results := function(input, option)
		if !success {
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		writer.WriteHeader(http.StatusOK)
		_ = templates.ExecuteTemplate(writer, "wordlist.tpl", results)
	}
}

func analyseHandler(templates *template.Template) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, request *http.Request) {
		input := request.FormValue("input")
		success, result := analyse(words[0], input)
		if !success {
			writer.WriteHeader(http.StatusBadRequest)
		} else {
			writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			writer.WriteHeader(http.StatusOK)
			_ = templates.ExecuteTemplate(writer, "analysis.tpl", result)
		}
	}
}

func exifUpload(templates *template.Template) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, request *http.Request) {
		file, _, err := request.FormFile("exifFile")
		if err != nil {
			writer.WriteHeader(http.StatusInternalServerError)
			_, _ = writer.Write([]byte("Error"))
			slog.Error("Error getting file", "error", err)
			return
		}
		defer func() {
			_ = file.Close()
		}()
		success, result := getImageResults(file)
		if !success {
			writer.WriteHeader(http.StatusBadRequest)
		} else {
			writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			writer.WriteHeader(http.StatusOK)
			_ = templates.ExecuteTemplate(writer, "imageinfo.tpl", result)
		}
	}
}

type FlagData struct {
	FullHost string
	Result   []flagInfo
}

func flagResult(templates *template.Template) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, request *http.Request) {
		input := request.FormValue("input")
		success, result := reduceResult(staticFiles, input)
		if !success {
			writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			writer.WriteHeader(http.StatusOK)
			_ = templates.ExecuteTemplate(writer, "flags.gohtml", nil)
		} else {
			writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			writer.WriteHeader(http.StatusOK)
			_ = templates.ExecuteTemplate(writer, "flags.gohtml", FlagData{
				FullHost: request.Host,
				Result:   result,
			})
		}
	}
}
