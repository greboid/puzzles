package main

import (
	"fmt"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/memory"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

const imagesFolder = "images/webp-resized/"
const flagsJson = "flags.json"

func main() {
	r, err := git.Clone(memory.NewStorage(), nil, &git.CloneOptions{
		URL: "https://github.com/csmith/flagdata",
	})
	slog.Info("Getting git repo")
	CheckIfError("cloning flags data", err)
	head, err := r.Head()
	CheckIfError("retrieving head ", err)
	commit, err := r.CommitObject(head.Hash())
	CheckIfError("getting commit", err)
	tree, err := commit.Tree()
	CheckIfError("getting git tree", err)
	slog.Info("Downloading flags.json")
	flagsData, err := tree.File(flagsJson)
	CheckIfError("getting flags.json file", err)
	flagsReader, err := flagsData.Reader()
	CheckIfError("getting flags.json file reader", err)
	body, err := io.ReadAll(flagsReader)
	CheckIfError("getting reading flags.json", err)
	_ = flagsReader.Close()
	err = os.WriteFile(filepath.Join(".", "static", "static", "flags.json"), body, 0777)
	CheckIfError("writing flags.json", err)
	slog.Info("Downloaded flags.json")
	fileIter := tree.Files()
	slog.Info("Downloading flag images")
	err = fileIter.ForEach(func(file *object.File) error {
		if after, ok := strings.CutPrefix(file.Name, imagesFolder); ok {
			filename := after
			reader, err := file.Reader()
			CheckIfError(fmt.Sprintf("error getting reader for file %s", filename), err)
			body, err := io.ReadAll(reader)
			CheckIfError(fmt.Sprintf("error reading file %s", filename), err)
			err = os.WriteFile(filepath.Join(".", "static", "static", "flags", filename), body, 0777)
			CheckIfError(fmt.Sprintf("error writing file %s", filename), err)
			_ = reader.Close()
			slog.Info("Downloaded file", "file", filename)
		}
		return nil
	})
	CheckIfError("getting flags", err)
	slog.Info("Flags data downloaded")
}

func CheckIfError(desc string, err error) {
	if err != nil {
		slog.Error("Error whilst "+desc, "error", err)
		os.Exit(1)
	}
}
