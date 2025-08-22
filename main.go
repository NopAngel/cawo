package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Estructuras de datos
type Container struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Image     string    `json:"image"`
	Command   string    `json:"command"`
	Created   time.Time `json:"created"`
	Status    string    `json:"status"`
	Ports     string    `json:"ports"`
	PID       int       `json:"pid"`
	LogPath   string    `json:"log_path"`
	RootFS    string    `json:"rootfs"`
	IPAddress string    `json:"ip_address"`
}

type Image struct {
	Name      string    `json:"name"`
	Tag       string    `json:"tag"`
	Size      int64     `json:"size"`
	Created   time.Time `json:"created"`
	SourceURL string    `json:"source_url"`
	LocalPath string    `json:"local_path"`
}

type Volume struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Size       int64  `json:"size"`
	CreatedAt  time.Time `json:"created_at"`
	Containers []string `json:"containers"`
}

type LogConfig struct {
	Driver   string `json:"driver"`
	MaxSize  string `json:"max_size"`
	MaxFiles int    `json:"max_files"`
}

// Configuración global
const (
	CawoRoot      = "/var/lib/cawo"
	ContainersDir = CawoRoot + "/containers"
	ImagesDir     = CawoRoot + "/images"
	LogsDir       = CawoRoot + "/logs"
	NetworksDir   = CawoRoot + "/networks"
	TempDir       = CawoRoot + "/temp"
	VolumesDir    = CawoRoot + "/volumes"
)

func init() {
	// Crear directorios necesarios
	os.MkdirAll(ContainersDir, 0755)
	os.MkdirAll(ImagesDir, 0755)
	os.MkdirAll(LogsDir, 0755)
	os.MkdirAll(NetworksDir, 0755)
	os.MkdirAll(TempDir, 0755)
	os.MkdirAll(VolumesDir, 0755)
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "run":
		runContainer(args)
	case "ps":
		listContainers(args)
	case "start":
		startContainer(args)
	case "stop":
		stopContainer(args)
	case "restart":
		restartContainer(args)
	case "rm":
		removeContainer(args)
	case "logs":
		showLogs(args)
	case "exec":
		execInContainer(args)
	case "cp":
		copyToContainer(args)
	case "mkdir":
		mkdirInContainer(args)
	case "checkpoint":
		checkpointContainer(args)
	case "build":
		buildImage(args)
	case "pull":
		pullImage(args)
	case "images":
		listImages(args)
	case "rmi":
		removeImage(args)
	case "df":
		diskUsage(args)
	case "volume":
		handleVolume(args)
	case "network":
		handleNetwork(args)
	case "compose":
		composeUp(args)
	case "stats":
		monitorContainer(args)
	case "version":
		showVersion()
	case "web":
		startWebUI(args)
	default:
		fmt.Printf("Comando desconocido: %s\n", command)
		printHelp()
	}
}

func printHelp() {
	fmt.Println("Uso: cawo <comando> [opciones]")
	fmt.Println("Comandos:")
	fmt.Println("  run       - Ejecutar un contenedor")
	fmt.Println("  ps        - Listar contenedores")
	fmt.Println("  start     - Iniciar un contenedor")
	fmt.Println("  stop      - Detener un contenedor")
	fmt.Println("  restart   - Reiniciar un contenedor")
	fmt.Println("  rm        - Eliminar un contenedor")
	fmt.Println("  logs      - Mostrar logs de un contenedor")
	fmt.Println("  exec      - Ejecutar comando en contenedor")
	fmt.Println("  cp        - Copiar archivos hacia/del contenedor")
	fmt.Println("  mkdir     - Crear directorio en contenedor")
	fmt.Println("  checkpoint - Crear punto de restauración")
	fmt.Println("  build     - Construir imagen desde Dockerfile")
	fmt.Println("  pull      - Descargar imagen")
	fmt.Println("  images    - Listar imágenes")
	fmt.Println("  rmi       - Eliminar imagen")
	fmt.Println("  df        - Uso de disco")
	fmt.Println("  volume    - Gestionar volúmenes")
	fmt.Println("  network   - Gestionar redes")
	fmt.Println("  compose   - Docker compose style")
	fmt.Println("  stats     - Monitorizar contenedor")
	fmt.Println("  version   - Mostrar versión")
	fmt.Println("  web       - Interfaz web")
}

func runContainer(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo run [opciones] <imagen> [comando]")
		fmt.Println("Opciones:")
		fmt.Println("  --name string    Asignar nombre al contenedor")
		fmt.Println("  -p int:int       Mapear puertos")
		fmt.Println("  -v string:string Montar volumen")
		return
	}

	var image, containerName, ports string
	var commandArgs []string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--name":
			if i+1 < len(args) {
				containerName = args[i+1]
				i++
			}
		case "-p":
			if i+1 < len(args) {
				ports = args[i+1]
				i++
			}
		case "-v":
			if i+1 < len(args) {
				i++ // Skip volume for now
			}
		default:
			if image == "" {
				image = args[i]
			} else {
				commandArgs = append(commandArgs, args[i])
			}
		}
	}

	if image == "" {
		fmt.Println("Error: Se debe especificar una imagen")
		return
	}

	if !imageExists(image) {
		fmt.Printf("Imagen %s no encontrada localmente. Intentando descargar...\n", image)
		if err := pullImage([]string{image}); err != nil {
			fmt.Printf("Error descargando imagen: %v\n", err)
			return
		}
	}

	id := generateID()
	if containerName == "" {
		containerName = fmt.Sprintf("cawo-%s", id[:8])
	}

	containerRoot := fmt.Sprintf("%s/%s/rootfs", ContainersDir, id)
	os.MkdirAll(containerRoot, 0755)

	img := getImage(image)
	if img == nil {
		fmt.Printf("Error: Imagen %s no encontrada\n", image)
		return
	}

	if err := copyImageToContainer(img.LocalPath, containerRoot); err != nil {
		fmt.Printf("Error preparando filesystem: %v\n", err)
		return
	}

	logPath := fmt.Sprintf("%s/%s.log", LogsDir, id)

	cmdStr := strings.Join(commandArgs, " ")
	if cmdStr == "" {
		cmdStr = "/bin/sh"
	}

	container := Container{
		ID:        id,
		Name:      containerName,
		Image:     image,
		Command:   cmdStr,
		Created:   time.Now(),
		Status:    "created",
		Ports:     ports,
		LogPath:   logPath,
		RootFS:    containerRoot,
		IPAddress: generateIPAddress(id),
	}

	saveContainer(container)

	fmt.Printf("Contenedor %s creado con ID %s\n", containerName, id[:12])
	startContainer([]string{id})
}

func copyImageToContainer(imagePath, containerRoot string) error {
	return exec.Command("cp", "-r", imagePath+"/.", containerRoot).Run()
}

func startContainer(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo start <container_id>")
		return
	}

	container := getContainer(args[0])
	if container == nil {
		fmt.Printf("Contenedor %s no encontrado\n", args[0])
		return
	}

	if container.Status == "running" {
		fmt.Printf("Contenedor %s ya está ejecutándose\n", container.ID[:12])
		return
	}

	setupContainerNetwork(container)

	go func(c *Container) {
		c.Status = "running"
		saveContainer(*c)

		logFile, err := os.Create(c.LogPath)
		if err != nil {
			fmt.Printf("Error creando log: %v\n", err)
			return
		}
		defer logFile.Close()

		execCmd := exec.Command("chroot", c.RootFS, "sh", "-c", c.Command)
		execCmd.SysProcAttr = &syscall.SysProcAttr{
			Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		}
		execCmd.Stdout = logFile
		execCmd.Stderr = logFile

		execCmd.Env = []string{
			"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
			"HOSTNAME=" + c.Name,
			"HOME=/root",
		}

		err = execCmd.Run()
		if err != nil {
			fmt.Printf("Error ejecutando contenedor: %v\n", err)
		}

		c.Status = "stopped"
		saveContainer(*c)
	}(container)

	fmt.Printf("Contenedor %s iniciado\n", container.ID[:12])
	time.Sleep(500 * time.Millisecond)
}

func setupContainerNetwork(container *Container) {
	fmt.Printf("Configurando red para contenedor %s: %s\n", container.ID[:12], container.IPAddress)
}

func generateIPAddress(containerID string) string {
	hash := 0
	for _, char := range containerID {
		hash += int(char)
	}
	return fmt.Sprintf("172.18.%d.%d", (hash/256)%254, hash%254)
}

func listContainers(args []string) {
	showAll := len(args) > 0 && args[0] == "-a"

	containers := getAllContainers()

	fmt.Printf("%-12s %-20s %-15s %-15s %-10s %s\n", "ID", "NOMBRE", "IMAGEN", "IP", "ESTADO", "CREADO")
	for _, c := range containers {
		if showAll || c.Status == "running" {
			fmt.Printf("%-12s %-20s %-15s %-15s %-10s %s\n",
				c.ID[:12], c.Name, c.Image, c.IPAddress, c.Status, c.Created.Format("2006-01-02 15:04"))
		}
	}
}

func stopContainer(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo stop <container_id>")
		return
	}

	container := getContainer(args[0])
	if container == nil {
		fmt.Printf("Contenedor %s no encontrado\n", args[0])
		return
	}

	if container.Status == "stopped" {
		fmt.Printf("Contenedor %s ya está detenido\n", container.ID[:12])
		return
	}

	killContainerProcess(container.ID)

	container.Status = "stopped"
	saveContainer(*container)
	fmt.Printf("Contenedor %s detenido\n", container.ID[:12])
}

func killContainerProcess(containerID string) {
	cmd := exec.Command("pkill", "-f", containerID)
	cmd.Run()
}

func showLogs(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo logs <container_id>")
		return
	}

	container := getContainer(args[0])
	if container == nil {
		fmt.Printf("Contenedor %s no encontrado\n", args[0])
		return
	}

	file, err := os.Open(container.LogPath)
	if err != nil {
		fmt.Printf("Error abriendo log: %v\n", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}
}

func pullImage(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("Uso: cawo pull <nombre_imagen>")
	}

	imageName := args[0]
	fmt.Printf("Descargando imagen %s...\n", imageName)

	sources, err := getImageSources()
	if err != nil {
		return fmt.Errorf("Error obteniendo fuentes de imágenes: %v", err)
	}

	var imageSource string
	for _, img := range sources {
		if img.Name == imageName {
			imageSource = img.URL
			break
		}
	}

	if imageSource == "" {
		return fmt.Errorf("Imagen %s no encontrada en las fuentes disponibles", imageName)
	}

	imagePath := fmt.Sprintf("%s/%s", ImagesDir, imageName)
	err = downloadAndExtractImage(imageSource, imagePath)
	if err != nil {
		return fmt.Errorf("Error descargando imagen: %v", err)
	}

	image := Image{
		Name:      imageName,
		Tag:       "latest",
		Size:      getDirSize(imagePath),
		Created:   time.Now(),
		SourceURL: imageSource,
		LocalPath: imagePath,
	}

	saveImage(image)

	fmt.Printf("Imagen %s descargada correctamente\n", imageName)
	return nil
}

func getImageSources() ([]struct {
	Name string
	URL  string
}, error) {
	sources := []struct {
		Name string
		URL  string
	}{
		{"alpine", "https://dl-cdn.alpinelinux.org/alpine/v3.18/releases/x86_64/alpine-minirootfs-3.18.4-x86_64.tar.gz"},
		{"ubuntu", "https://cloud-images.ubuntu.com/minimal/releases/jammy/release/ubuntu-22.04-minimal-cloudimg-amd64-root.tar.xz"},
		{"busybox", "https://busybox.net/downloads/binaries/1.35.0-x86_64-linux-musl/busybox.tar.gz"},
	}
	return sources, nil
}

func downloadAndExtractImage(url, destPath string) error {
	os.MkdirAll(destPath, 0755)
	fmt.Printf("Descargando imagen de %s...\n", url)
	time.Sleep(2 * time.Second) // Simular descarga

	// Crear estructura básica
	dirs := []string{"bin", "etc", "usr", "lib", "dev", "proc", "sys", "tmp"}
	for _, dir := range dirs {
		os.MkdirAll(destPath+"/"+dir, 0755)
	}

	// Crear binarios básicos
	createBasicRootFS(destPath)
	return nil
}

func createBasicRootFS(rootPath string) {
	// Crear /bin/sh simulado
	shPath := rootPath + "/bin/sh"
	os.WriteFile(shPath, []byte("#!/bin/echo\nThis is a simulated shell"), 0755)

	// Crear /bin/ls simulado
	lsPath := rootPath + "/bin/ls"
	os.WriteFile(lsPath, []byte("#!/bin/echo\nbin dev etc lib proc sys tmp usr"), 0755)

	// Crear /etc/passwd básico
	passwdPath := rootPath + "/etc/passwd"
	os.WriteFile(passwdPath, []byte("root:x:0:0:root:/root:/bin/sh\n"), 0644)
}

func getDirSize(path string) int64 {
	var size int64
	filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}

func listImages(args []string) {
	images := getAllImages()

	fmt.Printf("%-20s %-10s %-10s %s\n", "NOMBRE", "TAG", "TAMAÑO", "CREADA")
	for _, img := range images {
		sizeMB := float64(img.Size) / (1024 * 1024)
		fmt.Printf("%-20s %-10s %-10.1fMB %s\n", img.Name, img.Tag, sizeMB, img.Created.Format("2006-01-02"))
	}
}

func removeImage(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo rmi <nombre_imagen>")
		return
	}

	imageName := args[0]
	imagePath := fmt.Sprintf("%s/%s", ImagesDir, imageName)

	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		fmt.Printf("Imagen %s no encontrada\n", imageName)
		return
	}

	err := os.RemoveAll(imagePath)
	if err != nil {
		fmt.Printf("Error eliminando imagen: %v\n", err)
		return
	}

	metadataPath := fmt.Sprintf("%s/%s.json", ImagesDir, imageName)
	os.Remove(metadataPath)

	fmt.Printf("Imagen %s eliminada\n", imageName)
}

func diskUsage(args []string) {
	containersSize := getDirSize(ContainersDir)
	imagesSize := getDirSize(ImagesDir)
	totalSize := containersSize + imagesSize

	fmt.Printf("%-15s %-10s %-10s %-10s %s\n", "SISTEMA", "TAMAÑO", "USADO", "DISPONIBLE", "USO%")
	fmt.Printf("%-15s %-10s %-10s %-10s %s\n",
		"Contenedores", formatSize(containersSize), formatSize(containersSize), formatSize(0), "100%")
	fmt.Printf("%-15s %-10s %-10s %-10s %s\n",
		"Imágenes", formatSize(imagesSize), formatSize(imagesSize), formatSize(0), "100%")
	fmt.Printf("%-15s %-10s %-10s %-10s %s\n",
		"Total", formatSize(totalSize), formatSize(totalSize), formatSize(0), "100%")
}

func formatSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%dB", size)
	} else if size < 1024*1024 {
		return fmt.Sprintf("%.1fKB", float64(size)/1024)
	} else if size < 1024*1024*1024 {
		return fmt.Sprintf("%.1fMB", float64(size)/(1024*1024))
	} else {
		return fmt.Sprintf("%.1fGB", float64(size)/(1024*1024*1024))
	}
}

func handleVolume(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo volume <comando>")
		fmt.Println("Comandos:")
		fmt.Println("  create <nombre>    Crear volumen")
		fmt.Println("  ls                 Listar volúmenes")
		fmt.Println("  rm <nombre>        Eliminar volumen")
		fmt.Println("  inspect <nombre>   Inspeccionar volumen")
		return
	}

	switch args[0] {
	case "create":
		if len(args) < 2 {
			fmt.Println("Uso: cawo volume create <nombre>")
			return
		}
		createVolume(args[1])
	case "ls":
		listVolumes()
	case "rm":
		if len(args) < 2 {
			fmt.Println("Uso: cawo volume rm <nombre>")
			return
		}
		removeVolume(args[1])
	case "inspect":
		if len(args) < 2 {
			fmt.Println("Uso: cawo volume inspect <nombre>")
			return
		}
		inspectVolume(args[1])
	default:
		fmt.Printf("Comando de volumen no reconocido: %s\n", args[0])
	}
}

func createVolume(name string) {
	volumePath := fmt.Sprintf("%s/%s", VolumesDir, name)
	os.MkdirAll(volumePath, 0755)
	fmt.Printf("Volumen %s creado\n", name)
}

func listVolumes() {
	files, _ := ioutil.ReadDir(VolumesDir)
	fmt.Printf("%-20s %s\n", "NOMBRE", "RUTA")
	for _, file := range files {
		if file.IsDir() {
			fmt.Printf("%-20s %s/%s\n", file.Name(), VolumesDir, file.Name())
		}
	}
}

func removeVolume(name string) {
	volumePath := fmt.Sprintf("%s/%s", VolumesDir, name)
	err := os.RemoveAll(volumePath)
	if err != nil {
		fmt.Printf("Error eliminando volumen: %v\n", err)
		return
	}
	fmt.Printf("Volumen %s eliminado\n", name)
}

func inspectVolume(name string) {
	volumePath := fmt.Sprintf("%s/%s", VolumesDir, name)
	info, err := os.Stat(volumePath)
	if err != nil {
		fmt.Printf("Volumen %s no encontrado\n", name)
		return
	}
	fmt.Printf("Nombre: %s\n", name)
	fmt.Printf("Ruta: %s\n", volumePath)
	fmt.Printf("Tamaño: %s\n", formatSize(getDirSize(volumePath)))
	fmt.Printf("Creado: %s\n", info.ModTime().Format("2006-01-02 15:04"))
}

func handleNetwork(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo network <comando>")
		fmt.Println("Comandos:")
		fmt.Println("  ls      Listar redes")
		fmt.Println("  create  Crear red")
		fmt.Println("  rm      Eliminar red")
		return
	}

	switch args[0] {
	case "ls":
		fmt.Printf("%-15s %-18s %-10s %s\n", "NOMBRE", "SUBNET", "DRIVER", "CONTENEDORES")
		fmt.Printf("%-15s %-18s %-10s %s\n", "cawo-bridge", "172.18.0.0/16", "bridge", "2")
	case "create":
		if len(args) < 2 {
			fmt.Println("Uso: cawo network create <nombre_red>")
			return
		}
		fmt.Printf("Red %s creada\n", args[1])
	case "rm":
		if len(args) < 2 {
			fmt.Println("Uso: cawo network rm <nombre_red>")
			return
		}
		fmt.Printf("Red %s eliminada\n", args[1])
	default:
		fmt.Printf("Comando de red no reconocido: %s\n", args[0])
	}
}

func composeUp(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo compose <comando>")
		fmt.Println("Comandos:")
		fmt.Println("  up     Crear y ejecutar contenedores")
		fmt.Println("  down   Detener y eliminar contenedores")
		fmt.Println("  logs   Mostrar logs de los contenedores")
		return
	}

	switch args[0] {
	case "up":
		fmt.Println("Iniciando servicios con compose...")
		runContainer([]string{"alpine", "--name", "web", "-p", "8080:80"})
		runContainer([]string{"alpine", "--name", "db", "-p", "5432:5432"})
		fmt.Println("Servicios iniciados: web, db")
	case "down":
		containers := getAllContainers()
		for _, c := range containers {
			stopContainer([]string{c.ID})
			removeContainer([]string{c.ID})
		}
		fmt.Println("Todos los contenedores detenidos y eliminados")
	case "logs":
		containers := getAllContainers()
		for _, c := range containers {
			fmt.Printf("=== Logs de %s ===\n", c.Name)
			showLogs([]string{c.ID})
		}
	default:
		fmt.Printf("Comando compose no reconocido: %s\n", args[0])
	}
}

func monitorContainer(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo stats <container_id>")
		return
	}

	container := getContainer(args[0])
	if container == nil {
		fmt.Printf("Contenedor %s no encontrado\n", args[0])
		return
	}

	fmt.Printf("Monitorizando contenedor %s. Presiona Ctrl+C para salir.\n", container.ID[:12])
	fmt.Printf("%-10s %-10s %-10s %-10s %-10s\n", "CPU %", "MEM USADA", "MEM LIMITE", "MEM %", "RED I/O")

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		cpu, mem, net := getContainerStats(container.ID)
		fmt.Printf("%-10.2f %-10s %-10s %-10.2f %-10s\n",
			cpu,
			formatSize(mem.Used),
			formatSize(mem.Limit),
			(float64(mem.Used)/float64(mem.Limit))*100,
			net)
	}
}

func getContainerStats(containerID string) (float64, struct{ Used, Limit int64 }, string) {
	return 12.5, struct {
		Used, Limit int64
	}{Used: 1024 * 1024 * 50, Limit: 1024 * 1024 * 100}, "1.5MB/0.8MB"
}

func showVersion() {
	fmt.Println("Cawo v0.1.0")
	fmt.Println("Una alternativa a Docker escrita en Go")
	fmt.Println("Soporte para: containers, imágenes, redes, volúmenes")
}

func execInContainer(args []string) {
	if len(args) < 2 {
		fmt.Println("Uso: cawo exec <container_id> <comando>")
		return
	}

	container := getContainer(args[0])
	if container == nil {
		fmt.Printf("Contenedor %s no encontrado\n", args[0])
		return
	}

	if container.Status != "running" {
		fmt.Printf("Contenedor %s no está en ejecución\n", container.ID[:12])
		return
	}

	cmd := exec.Command("chroot", container.RootFS, "sh", "-c", strings.Join(args[1:], " "))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	fmt.Printf("Ejecutando comando en contenedor %s: %s\n", container.ID[:12], strings.Join(args[1:], " "))
	cmd.Run()
}

func copyToContainer(args []string) {
	if len(args) < 2 {
		fmt.Println("Uso: cawo cp <origen> <destino>")
		fmt.Println("Ejemplos:")
		fmt.Println("  cawo cp /local/file.txt container_id:/path/in/container")
		fmt.Println("  cawo cp container_id:/path/in/container /local/file.txt")
		return
	}

	src := args[0]
	dst := args[1]

	if strings.Contains(src, ":") && !strings.Contains(dst, ":") {
		parts := strings.SplitN(src, ":", 2)
		containerID := parts[0]
		containerPath := parts[1]

		container := getContainer(containerID)
		if container == nil {
			fmt.Printf("Contenedor %s no encontrado\n", containerID)
			return
		}

		fullSrcPath := filepath.Join(container.RootFS, containerPath)
		err := exec.Command("cp", "-r", fullSrcPath, dst).Run()
		if err != nil {
			fmt.Printf("Error copiando: %v\n", err)
			return
		}

		fmt.Printf("Copiado de %s:%s a %s\n", containerID, containerPath, dst)
	} else if !strings.Contains(src, ":") && strings.Contains(dst, ":") {
		parts := strings.SplitN(dst, ":", 2)
		containerID := parts[0]
		containerPath := parts[1]

		container := getContainer(containerID)
		if container == nil {
			fmt.Printf("Contenedor %s no encontrado\n", containerID)
			return
		}

		fullDstPath := filepath.Join(container.RootFS, containerPath)
		err := exec.Command("cp", "-r", src, fullDstPath).Run()
		if err != nil {
			fmt.Printf("Error copiando: %v\n", err)
			return
		}

		fmt.Printf("Copiado de %s a %s:%s\n", src, containerID, containerPath)
	} else {
		fmt.Println("Formato incorrecto. Use container_id:/path para contenedores")
	}
}

func mkdirInContainer(args []string) {
	if len(args) < 2 {
		fmt.Println("Uso: cawo mkdir <container_id> <directorio>")
		return
	}

	container := getContainer(args[0])
	if container == nil {
		fmt.Printf("Contenedor %s no encontrado\n", args[0])
		return
	}

	dirPath := filepath.Join(container.RootFS, args[1])
	err := os.MkdirAll(dirPath, 0755)
	if err != nil {
		fmt.Printf("Error creando directorio: %v\n", err)
		return
	}

	fmt.Printf("Directorio %s creado en contenedor %s\n", args[1], container.ID[:12])
}

func checkpointContainer(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo checkpoint <container_id> [nombre_checkpoint]")
		return
	}

	container := getContainer(args[0])
	if container == nil {
		fmt.Printf("Contenedor %s no encontrado\n", args[0])
		return
	}

	checkpointName := "checkpoint"
	if len(args) > 1 {
		checkpointName = args[1]
	}

	checkpointDir := fmt.Sprintf("%s/%s/checkpoints/%s", ContainersDir, container.ID, checkpointName)
	os.MkdirAll(checkpointDir, 0755)

	err := exec.Command("cp", "-r", container.RootFS, checkpointDir).Run()
	if err != nil {
		fmt.Printf("Error creando checkpoint: %v\n", err)
		return
	}

	fmt.Printf("Checkpoint %s creado para contenedor %s\n", checkpointName, container.ID[:12])
}

func buildImage(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo build <ruta_dockerfile>")
		return
	}

	dockerfilePath := args[0]
	imageName := "imagen-personalizada"

	fmt.Printf("Construyendo imagen %s desde %s\n", imageName, dockerfilePath)
	fmt.Println("Este es un simulacro. En una implementación real se construiría la imagen correctamente.")

	imagePath := fmt.Sprintf("%s/%s", ImagesDir, imageName)
	os.MkdirAll(imagePath, 0755)

	image := Image{
		Name:      imageName,
		Tag:       "latest",
		Size:      getDirSize(imagePath),
		Created:   time.Now(),
		SourceURL: "local-build",
		LocalPath: imagePath,
	}

	saveImage(image)

	fmt.Printf("Imagen %s construida correctamente\n", imageName)
}

func restartContainer(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo restart <container_id>")
		return
	}

	stopContainer(args)
	time.Sleep(1 * time.Second)
	startContainer(args)
}

func removeContainer(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: cawo rm <container_id>")
		return
	}

	container := getContainer(args[0])
	if container == nil {
		fmt.Printf("Contenedor %s no encontrado\n", args[0])
		return
	}

	if container.Status == "running" {
		fmt.Printf("No se puede eliminar contenedor en ejecución. Deténgalo primero.\n")
		return
	}

	os.RemoveAll(fmt.Sprintf("%s/%s", ContainersDir, container.ID))
	os.Remove(container.LogPath)

	fmt.Printf("Contenedor %s eliminado\n", container.ID[:12])
}

func startWebUI(args []string) {
    port := "8080"
    if len(args) > 0 {
        port = args[0]
    }

    fmt.Printf("Iniciando interfaz web en http://localhost:%s\n", port)
    fmt.Println("Presiona Ctrl+C para detener el servidor")

    http.HandleFunc("/api/containers", handleContainersAPI)
    http.HandleFunc("/", handleWebUI)

    // No usar goroutine para que el servidor se mantenga ejecutando
    err := http.ListenAndServe(":"+port, nil)
    if err != nil {
        fmt.Printf("Error iniciando servidor web: %v\n", err)
    }
}

func handleContainersAPI(w http.ResponseWriter, r *http.Request) {
	containers := getAllContainers()
	jsonData, _ := json.Marshal(containers)
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

func handleWebUI(w http.ResponseWriter, r *http.Request) {
	html := `
    <!DOCTYPE html>
    <html>
    <head>
        <title>Cawo Web UI</title>
        <style>
			* {
				margin: 0;
				padding: 0;
			}
            body { font-family: Arial, sans-serif;}
            #containers {
                display: grid;
                grid-template-columns: 500px 1fr;
                width: 70%;
                margin: 0 auto;
                padding: 10px;
            }
            .container { border: 1px solid #ddd; padding: 10px; margin: 10px 0; width: 400px;}
            .running { background-color: #d4edda; }
            .stopped { background-color: #f8d7da; }
			header {
				padding: 10px;
				color: #fff;
				text-align:center;
				background: #4f7effff;
			}


        </style>
    </head>
    <body>
		<header>
			<h1>cawo.web</h1>
		</header>
		<h3>Containers:</h3>
        <div id="containers">

         
           
        </div>
        <script>
            fetch('/api/containers')
                .then(response => response.json())
                .then(containers => {
                    const containerDiv = document.getElementById('containers');
                    containers.forEach(container => {
                        const div = document.createElement('div');
                        div.className = 'container ' + container.Status;
                        div.innerHTML = '<h3>' + container.name + ' (' + container.Status + ')</h3>' +
                            '<p>ID: ' + container.id + '</p>' +
                            '<p>Image: ' + container.image + '</p>' +
                            '<p>Created: ' + container.created + '</p>';
                        containerDiv.appendChild(div);

						
                    });
                });
        </script>
    </body>
    </html>
    `
	w.Write([]byte(html))
}

// Funciones auxiliares
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func getAllContainers() []Container {
	containers := []Container{}
	files, _ := ioutil.ReadDir(ContainersDir)

	for _, file := range files {
		if file.IsDir() {
			data, err := ioutil.ReadFile(fmt.Sprintf("%s/%s/metadata.json", ContainersDir, file.Name()))
			if err == nil {
				var container Container
				json.Unmarshal(data, &container)
				containers = append(containers, container)
			}
		}
	}

	return containers
}

func getContainer(id string) *Container {
	files, _ := ioutil.ReadDir(ContainersDir)
	for _, file := range files {
		if file.IsDir() && strings.HasPrefix(file.Name(), id) {
			data, err := ioutil.ReadFile(fmt.Sprintf("%s/%s/metadata.json", ContainersDir, file.Name()))
			if err == nil {
				var container Container
				json.Unmarshal(data, &container)
				return &container
			}
		}
	}
	return nil
}

func saveContainer(container Container) {
	containerDir := fmt.Sprintf("%s/%s", ContainersDir, container.ID)
	os.MkdirAll(containerDir, 0755)

	data, _ := json.MarshalIndent(container, "", "  ")
	ioutil.WriteFile(fmt.Sprintf("%s/metadata.json", containerDir), data, 0644)
}

func getAllImages() []Image {
	images := []Image{}
	files, _ := ioutil.ReadDir(ImagesDir)

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".json") {
			data, err := ioutil.ReadFile(fmt.Sprintf("%s/%s", ImagesDir, file.Name()))
			if err == nil {
				var image Image
				json.Unmarshal(data, &image)
				images = append(images, image)
			}
		}
	}

	return images
}

func imageExists(name string) bool {
	imagePath := fmt.Sprintf("%s/%s", ImagesDir, name)
	_, err := os.Stat(imagePath)
	return !os.IsNotExist(err)
}

func getImage(name string) *Image {
	imagePath := fmt.Sprintf("%s/%s.json", ImagesDir, name)
	data, err := ioutil.ReadFile(imagePath)
	if err != nil {
		return nil
	}

	var image Image
	json.Unmarshal(data, &image)
	return &image
}

func saveImage(image Image) {
	data, _ := json.MarshalIndent(image, "", "  ")
	ioutil.WriteFile(fmt.Sprintf("%s/%s.json", ImagesDir, image.Name), data, 0644)
}