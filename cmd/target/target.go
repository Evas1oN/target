package main

import (
	"archive/tar"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/ulikunitz/xz"
)

func main() {
	// pReader, pWriter := io.Pipe()

	resp, err := http.Get("https://nodejs.org/dist/v25.1.0/node-v25.1.0-linux-x64.tar.xz")
	// resp, err := http.Get("https://td.telegram.org/tlinux/tsetup.6.2.4.tar.xz")
	if err != nil {
		log.Fatal(err)
	}

	xzReader, err := xz.NewReader(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	tarReader := tar.NewReader(xzReader)

	for {
		header, err := tarReader.Next()

		if err == io.EOF {
			break
		}

		if err != nil {
			log.Fatal(err)
		}

		log.Print(header.Name)

		if header.Typeflag == tar.TypeDir {
			os.Mkdir(header.Name, os.ModePerm)
			continue
		}

		file, err := os.Create(header.Name)
		if err != nil {
			log.Fatal(err)
		}

		file.ReadFrom(tarReader)
	}
}
