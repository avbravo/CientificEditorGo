package main

import (
	"cientificeditor/internal/server"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"
)

func main() {
	port := flag.Int("port", 8787, "Puerto local del servidor CientificEditor")
	noBrowser := flag.Bool("no-browser", false, "No abrir automáticamente el navegador")
	browserMode := flag.Bool("browser", false, "Abrir en una pestaña normal del navegador predeterminado")
	flag.Parse()

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// Si el puerto está ocupado, elige uno libre automáticamente
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("No se pudo iniciar servidor local: %v", err)
		}
	}

	url := fmt.Sprintf("http://%s", ln.Addr().String())
	log.Printf("🔬 CientificEditor (Go) ejecutándose en %s", url)

	if !*noBrowser {
		go func() {
			time.Sleep(300 * time.Millisecond)
			if *browserMode {
				openInBrowser(url)
			} else {
				openDesktopWindow(url)
			}
		}()
	}

	if err := http.Serve(ln, server.NewMux()); err != nil {
		log.Fatalf("Error en servidor HTTP: %v", err)
	}
}

func openInBrowser(url string) {
	if runtime.GOOS == "linux" {
		_ = exec.Command("xdg-open", url).Start()
	}
}

func openDesktopWindow(url string) {
	if runtime.GOOS == "linux" {
		// Intenta abrir en modo ventana de escritorio sin barras (--app) si Chromium/Chrome está presente
		for _, bin := range []string{"google-chrome", "chromium", "chromium-browser", "brave-browser"} {
			if path, err := exec.LookPath(bin); err == nil {
				_ = exec.Command(path, "--app="+url, "--window-size=1400,880").Start()
				return
			}
		}
		_ = exec.Command("xdg-open", url).Start()
	}
}
