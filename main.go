package main

import (
	"fmt"
	"os"
	"os/exec"
)

func DocxToPdf(inputPath string, outputDir string) error {
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("файл не найден: %s", inputPath)
	}

	sofficePath := `C:\Program Files\LibreOffice\program\soffice.exe`
	cmd := exec.Command(sofficePath, "--headless", "--convert-to", "pdf", "--outdir", outputDir, inputPath)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ошибка конвертации: %v, вывод: %s", err, string(output))
	}

	fmt.Println("LibreOffice output:", string(output))
	return nil
}

func main() {
	inputFile := "done_vacation.docx"

	outputFolder := "."

	fmt.Printf("Начинаем конвертацию %s в PDF...\n", inputFile)

	err := DocxToPdf(inputFile, outputFolder)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	} else {
		fmt.Println("Успешно! Файл конвертирован.")
	}
}
