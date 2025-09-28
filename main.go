package main

import (
	"bufio"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	serverURL        = "http://srv.msk01.gigacorp.local/_stats"
	loadThreshold    = 30.0
	memoryThreshold  = 0.8  // 80%
	diskThreshold    = 0.9  // 90%
	networkThreshold = 0.9  // 90%
	errorThreshold   = 3    // максимальное количество ошибок
)

func main() {
	errorCount := 0
	
	for {
		// Выполняем HTTP GET запрос
		resp, err := http.Get(serverURL)
		if err != nil {
			errorCount++
			if errorCount >= errorThreshold {
				fmt.Println("Unable to fetch server statistic")
				return
			}
			time.Sleep(5 * time.Second)
			continue
		}

		// Проверяем статус ответа
		if resp.StatusCode != http.StatusOK {
			errorCount++
			resp.Body.Close()
			if errorCount >= errorThreshold {
				fmt.Println("Unable to fetch server statistic")
				return
			}
			time.Sleep(5 * time.Second)
			continue
		}

		// Читаем и обрабатываем данные
		scanner := bufio.NewScanner(resp.Body)
		if scanner.Scan() {
			data := scanner.Text()
			if processData(data) {
				errorCount = 0 // Сбрасываем счетчик ошибок при успешной обработке
			} else {
				errorCount++
			}
		} else {
			errorCount++
		}

		resp.Body.Close()

		if errorCount >= errorThreshold {
			fmt.Println("Unable to fetch server statistic")
			return
		}

		time.Sleep(5 * time.Second)
	}
}

func processData(data string) bool {
	values := strings.Split(data, ",")
	if len(values) != 6 {
		return false
	}

	// Парсим значения
	loadAvg, err := strconv.ParseFloat(values[0], 64)
	if err != nil {
		return false
	}

	totalMemory, err := strconv.ParseUint(values[1], 10, 64)
	if err != nil {
		return false
	}

	usedMemory, err := strconv.ParseUint(values[2], 10, 64)
	if err != nil {
		return false
	}

	totalDisk, err := strconv.ParseUint(values[3], 10, 64)
	if err != nil {
		return false
	}

	usedDisk, err := strconv.ParseUint(values[4], 10, 64)
	if err != nil {
		return false
	}

	totalNetwork, err := strconv.ParseUint(values[5], 10, 64)
	if err != nil {
		return false
	}

	// Проверяем условия

	// 1. Load Average
	if loadAvg > loadThreshold {
		fmt.Printf("Load Average is too high: %.2f\n", loadAvg)
	}

	// 2. Memory usage
	if totalMemory > 0 {
		memoryUsage := float64(usedMemory) / float64(totalMemory)
		if memoryUsage > memoryThreshold {
			fmt.Printf("Memory usage too high: %.0f%%\n", memoryUsage*100)
		}
	}

	// 3. Disk space
	if totalDisk > 0 {
		diskUsage := float64(usedDisk) / float64(totalDisk)
		if diskUsage > diskThreshold {
			freeSpaceMB := float64(totalDisk-usedDisk) / (1024 * 1024)
			fmt.Printf("Free disk space is too low: %.0f Mb left\n", freeSpaceMB)
		}
	}

	// 4. Network bandwidth
	if totalNetwork > 0 {
		// Используем usedMemory как показатель текущей загрузки сети
		// (поскольку в данных нет отдельного поля для текущей загрузки)
		networkUsage := float64(usedMemory) / float64(totalNetwork)
		if networkUsage > networkThreshold {
			availableBandwidthMbit := float64(totalNetwork-usedMemory) / 125000 // 1000000/8 = 125000 (байт/с в Мбит/с)
			fmt.Printf("Network bandwidth usage high: %.0f Mbit/s available\n", availableBandwidthMbit)
		}
	}

	return true
}