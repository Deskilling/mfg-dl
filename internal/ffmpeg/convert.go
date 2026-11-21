package ffmpeg

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/Deskilling/gopkg/pkg/filesystem"
)

func ConvertTSFilesToVideo(directory, output string, args []string) (err error) {
	err = filesystem.CreatePath(output)
	if err != nil {
		return fmt.Errorf("failed creating video file: %w", err)
	}

	tsFiles, err := filesystem.ReadDirectory(directory, ".ts")
	if err != nil {
		return err
	}

	if len(tsFiles) == 0 {
		return fmt.Errorf("no .ts files found in directory %s", directory)

	}

	sort.Slice(tsFiles, func(i, j int) bool {
		nameI := tsFiles[i].Name()
		nameJ := tsFiles[j].Name()

		numStrI := nameI[:len(nameI)-len(filepath.Ext(nameI))]
		numStrJ := nameJ[:len(nameJ)-len(filepath.Ext(nameJ))]

		numI, errI := strconv.Atoi(numStrI)
		numJ, errJ := strconv.Atoi(numStrJ)

		if errI != nil || errJ != nil {
			return nameI < nameJ
		}
		return numI < numJ
	})

	listPath := filepath.Join(directory, "segments.txt")
	listFile, err := os.Create(listPath) // #nosec G304 -- directory is our own temp dir
	if err != nil {
		return err
	}

	for _, file := range tsFiles {
		_, err = fmt.Fprintf(listFile, "file '%s'\n", file.Name())
		if err != nil {
			_ = listFile.Close()
			return err
		}
	}

	err = listFile.Close()
	if err != nil {
		return err
	}

	var finalArgs []string
	for _, arg := range args {
		switch arg {
		case "input":
			finalArgs = append(finalArgs, "-i", listPath)
		case "output":
			finalArgs = append(finalArgs, output)
		default:
			finalArgs = append(finalArgs, arg)
		}
	}

	cmd := exec.Command("ffmpeg", finalArgs...) // #nosec G204 -- args come from the user config

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
