package borrarpantalla

import (
		"os"
		"os/exec"
		"runtime"

)

func LimpiarPantalla() {
	var cmd *exec.Cmd

	// Identificamos el sistema operativo
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls") // Comando para Windows
	} else {
		cmd = exec.Command("clear") // Comando para Linux / macOS
	}

	// Conectamos la salida del comando con la salida estándar del sistema
	cmd.Stdout = os.Stdout
	cmd.Run()
}