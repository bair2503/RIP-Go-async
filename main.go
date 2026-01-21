package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Структуры для данных
type AsyncRequest struct {
	CalculationID int    `json:"calculation_id"`
	AuthToken     string `json:"auth_token"`
	Data          string `json:"data"`
}

type AsyncResponse struct {
	CalculationID int    `json:"calculation_id"`
	Result        string `json:"result"`
	Success       bool   `json:"success"`
	Timestamp     string `json:"timestamp"`
}

type FunctionData struct {
	ID      int    `json:"id"`
	Title   string `json:"function_title"`
	Operand string `json:"operand"`
	Result  string `json:"result"`
}

type CalculationData struct {
	ID                int            `json:"id"`
	Status            string         `json:"status"`
	FunctionincalcSet []FunctionData `json:"functionincalc_set"`
}

// Константы
const (
	MAIN_SERVICE_URL = "https://192.168.1.48:8001/api/async/update-result/"
	DJANGO_API_URL   = "https://192.168.1.48:8001/api"
	ASYNC_TOKEN      = "secretkey12345678"
	PORT             = ":8082"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== Асинхронный сервис калькулятора ===")
	fmt.Println("Порт:", PORT)
	fmt.Println("Основной сервис:", MAIN_SERVICE_URL)
	fmt.Println("Токен:", ASYNC_TOKEN)
	fmt.Println("=======================================")

	http.HandleFunc("/api/calculate", calculateHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/test-calc", testCalculationHandler)

	log.Printf("Сервис запущен на порту %s", PORT)
	log.Fatal(http.ListenAndServe(PORT, nil))
}

// Обработчики
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":   "ok",
		"service":  "async-calculator",
		"version":  "1.0",
		"features": "НОД, квадратные уравнения, факториал, числа Фибоначчи",
	})
}

func testCalculationHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Делаем реальные вызовы с правильной обработкой двух возвращаемых значений
	results := make(map[string]map[string]interface{})

	// Тест 1: НОД - ПРАВИЛЬНАЯ ОБРАБОТКА двух значений
	gcdResult, gcdSuccess := calculateGCD("12,18")
	results["НОД(12, 18)"] = map[string]interface{}{
		"result":  gcdResult,
		"success": gcdSuccess,
		"type":    "НОД",
	}

	// Тест 2: Квадратное уравнение
	quadResult, quadSuccess := calculateQuadratic("1,-3,2")
	results["Квадратное уравнение(1, -3, 2)"] = map[string]interface{}{
		"result":  quadResult,
		"success": quadSuccess,
		"type":    "Квадратное уравнение",
	}

	// Тест 3: Факториал
	factResult, factSuccess := calculateFactorial("5")
	results["Факториал(5)"] = map[string]interface{}{
		"result":  factResult,
		"success": factSuccess,
		"type":    "Факториал",
	}

	// Тест 4: Фибоначчи
	fibResult, fibSuccess := calculateFibonacci("10")
	results["Фибоначчи(10)"] = map[string]interface{}{
		"result":  fibResult,
		"success": fibSuccess,
		"type":    "Числа Фибоначчи",
	}

	// Тест 5: Ошибка НОД
	gcdErrResult, gcdErrSuccess := calculateGCD("12,abc")
	results["Ошибка НОД(12, abc)"] = map[string]interface{}{
		"result":  gcdErrResult,
		"success": gcdErrSuccess,
		"type":    "НОД (ошибка)",
	}

	// Тест 6: Ошибка уравнения
	quadErrResult, quadErrSuccess := calculateQuadratic("0,1,2")
	results["Ошибка уравнения(0, 1, 2)"] = map[string]interface{}{
		"result":  quadErrResult,
		"success": quadErrSuccess,
		"type":    "Квадратное уравнение (ошибка)",
	}

	response := map[string]interface{}{
		"service":   "async-calculator",
		"version":   "1.0",
		"tests":     len(results),
		"timestamp": time.Now().Format(time.RFC3339),
		"results":   results,
	}

	json.NewEncoder(w).Encode(response)
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("📥 Получен запрос на асинхронный расчет")

	var req AsyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	if req.AuthToken != ASYNC_TOKEN {
		sendError(w, "Invalid authentication token", http.StatusUnauthorized)
		return
	}

	log.Printf("🔢 Расчет для заявки #%d", req.CalculationID)

	// Имитируем задержку 5-10 секунд
	delay := 5 + rand.Intn(6)
	log.Printf("⏳ Задержка: %d секунд", delay)

	// Запускаем расчет
	go processRealCalculation(req.CalculationID, delay)

	// Немедленный ответ
	resp := AsyncResponse{
		CalculationID: req.CalculationID,
		Result:        fmt.Sprintf("Расчет начат, ожидайте %d секунд", delay),
		Success:       true,
		Timestamp:     time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(resp)
}

// 🔥 ОСНОВНАЯ ФУНКЦИЯ РАСЧЕТА
func processRealCalculation(calcID int, delay int) {
	time.Sleep(time.Duration(delay) * time.Second)

	log.Printf("🧮 Начинаем реальный расчет для заявки #%d", calcID)

	// 1. Получаем данные заявки
	calcData, err := getCalculationData(calcID)
	if err != nil {
		log.Printf("❌ Ошибка получения данных: %v", err)
		sendErrorResult(calcID, fmt.Sprintf("Ошибка получения данных: %v", err), false)
		return
	}

	if len(calcData.FunctionincalcSet) == 0 {
		log.Printf("⚠️ В заявке #%d нет функций", calcID)
		sendErrorResult(calcID, "В заявке нет функций для расчета", false)
		return
	}

	// 2. Выполняем расчеты
	results := []string{}
	successCount := 0
	totalCount := len(calcData.FunctionincalcSet)

	for i, funcItem := range calcData.FunctionincalcSet {
		log.Printf("  📊 Функция %d: %s, операнд: %s", i+1, funcItem.Title, funcItem.Operand)

		result, success := calculateFunction(funcItem.Title, funcItem.Operand)
		results = append(results, fmt.Sprintf("%s: %s", funcItem.Title, result))

		if success {
			successCount++
		}
	}

	// 3. Формируем итог
	allSuccess := successCount == totalCount
	successRate := float64(successCount) / float64(totalCount) * 100

	finalResult := fmt.Sprintf("✅ РАСЧЕТ ЗАВЕРШЕН\n")
	finalResult += fmt.Sprintf("⏱ Время: %d секунд\n", delay)
	finalResult += fmt.Sprintf("📊 Успешно: %d/%d функций (%.0f%%)\n", successCount, totalCount, successRate)
	finalResult += fmt.Sprintf("📅 %s\n\n", time.Now().Format("02.01.2006 15:04:05"))

	if len(results) > 0 {
		finalResult += "📋 РЕЗУЛЬТАТЫ:\n"
		for i, res := range results {
			finalResult += fmt.Sprintf("%d. %s\n", i+1, res)
		}
	}

	if allSuccess {
		finalResult += "\n🎉 Все вычисления выполнены успешно!"
	} else {
		finalResult += fmt.Sprintf("\n⚠️ Некоторые вычисления завершились с ошибками (%d из %d)", totalCount-successCount, totalCount)
	}

	log.Printf("📤 Отправляем результат для заявки #%d", calcID)
	sendToMainService(calcID, finalResult, allSuccess)
}

// 🔥 РЕАЛЬНЫЕ ВЫЧИСЛЕНИЯ
func calculateFunction(title, operand string) (string, bool) {
	// Очищаем операнд
	operand = strings.ReplaceAll(operand, " ", "")

	switch strings.ToLower(title) {
	case "нд", "нод", "gcd":
		return calculateGCD(operand)
	case "квадратное уравнение", "уравнение", "quadratic":
		return calculateQuadratic(operand)
	case "факториал", "factorial":
		return calculateFactorial(operand)
	case "числа фибоначчи", "фибоначчи", "fibonacci":
		return calculateFibonacci(operand)
	default:
		return fmt.Sprintf("Неизвестная функция: %s", title), false
	}
}

// НОД (Наибольший общий делитель)
func calculateGCD(operand string) (string, bool) {
	parts := strings.Split(operand, ",")
	if len(parts) != 2 {
		return "Ошибка: нужно 2 числа через запятую", false
	}

	a, err1 := strconv.Atoi(parts[0])
	b, err2 := strconv.Atoi(parts[1])

	if err1 != nil || err2 != nil {
		return "Ошибка: неверный формат чисел", false
	}

	if a == 0 && b == 0 {
		return "НОД(0,0) = 0 (по определению)", true
	}

	// Алгоритм Евклида
	origA, origB := a, b
	for b != 0 {
		a, b = b, a%b
	}

	gcd := abs(a)
	return fmt.Sprintf("НОД(%d,%d) = %d", origA, origB, gcd), true
}

// Квадратное уравнение ax² + bx + c = 0
func calculateQuadratic(operand string) (string, bool) {
	parts := strings.Split(operand, ",")
	if len(parts) != 3 {
		return "Ошибка: нужно 3 коэффициента (a,b,c)", false
	}

	a, err1 := strconv.ParseFloat(parts[0], 64)
	b, err2 := strconv.ParseFloat(parts[1], 64)
	c, err3 := strconv.ParseFloat(parts[2], 64)

	if err1 != nil || err2 != nil || err3 != nil {
		return "Ошибка: неверный формат коэффициентов", false
	}

	if a == 0 {
		return "Ошибка: коэффициент 'a' не может быть 0", false
	}

	// Дискриминант
	D := b*b - 4*a*c
	equation := fmt.Sprintf("%.0fx²", a)

	if b != 0 {
		if b > 0 {
			equation += fmt.Sprintf("+%.0fx", b)
		} else {
			equation += fmt.Sprintf("%.0fx", b)
		}
	}

	if c != 0 {
		if c > 0 {
			equation += fmt.Sprintf("+%.0f", c)
		} else {
			equation += fmt.Sprintf("%.0f", c)
		}
	}

	equation += "=0"

	if D < 0 {
		return fmt.Sprintf("%s: Нет действительных корней (D=%.2f)", equation, D), true
	} else if D == 0 {
		x := -b / (2 * a)
		return fmt.Sprintf("%s: x = %.2f (D=0)", equation, x), true
	} else {
		x1 := (-b + math.Sqrt(D)) / (2 * a)
		x2 := (-b - math.Sqrt(D)) / (2 * a)
		return fmt.Sprintf("%s: x₁ = %.2f, x₂ = %.2f (D=%.2f)", equation, x1, x2, D), true
	}
}

// Факториал n!
func calculateFactorial(operand string) (string, bool) {
	n, err := strconv.Atoi(operand)
	if err != nil {
		return "Ошибка: нужно целое число", false
	}

	if n < 0 {
		return "Ошибка: факториал отрицательного числа не определен", false
	}

	if n > 20 { // Ограничение для int64
		return "Ошибка: число слишком большое (>20)", false
	}

	result := int64(1)
	for i := 2; i <= n; i++ {
		result *= int64(i)
	}

	return fmt.Sprintf("%d! = %d", n, result), true
}

// Число Фибоначчи F(n)
func calculateFibonacci(operand string) (string, bool) {
	n, err := strconv.Atoi(operand)
	if err != nil {
		return "Ошибка: нужно целое число", false
	}

	if n <= 0 {
		return "Ошибка: номер должен быть положительным", false
	}

	if n > 50 {
		return "Ошибка: номер слишком большой (>50)", false
	}

	// Последовательность Фибоначчи
	if n == 1 {
		return "F(1) = 0", true
	}
	if n == 2 {
		return "F(2) = 1", true
	}

	a, b := 0, 1
	sequence := "0, 1"

	for i := 3; i <= n; i++ {
		a, b = b, a+b
		sequence += fmt.Sprintf(", %d", b)
	}

	return fmt.Sprintf("F(%d) = %d\nПоследовательность: %s", n, b, sequence), true
}

// 🔥 ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ
func getCalculationData(calcID int) (*CalculationData, error) {
	url := fmt.Sprintf("%s/calculations/%d/", DJANGO_API_URL, calcID)

	// Настройка HTTP клиента для HTTPS
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // Игнорируем SSL ошибки
	}
	client := &http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var data CalculationData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("ошибка парсинга JSON: %v", err)
	}

	return &data, nil
}

func sendErrorResult(calcID int, message string, success bool) {
	payload := map[string]interface{}{
		"calculation_id": calcID,
		"auth_token":     ASYNC_TOKEN,
		"result":         fmt.Sprintf("❌ ОШИБКА: %s", message),
		"success":        success,
	}

	sendPayload(payload)
}

func sendToMainService(calcID int, result string, success bool) {
	payload := map[string]interface{}{
		"calculation_id": calcID,
		"auth_token":     ASYNC_TOKEN,
		"result":         result,
		"success":        success,
	}

	sendPayload(payload)
}

func sendPayload(payload map[string]interface{}) {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("❌ Ошибка маршалинга JSON: %v", err)
		return
	}

	// Настройка HTTP клиента для HTTPS
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // Игнорируем SSL ошибки
	}
	client := &http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
	}

	resp, err := client.Post(MAIN_SERVICE_URL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("❌ Ошибка отправки: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		log.Printf("✅ Результат успешно отправлен")
	} else {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("⚠️ Основной сервис вернул %d: %s", resp.StatusCode, string(body))
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{
		"error":   message,
		"status":  "error",
		"service": "async-calculator",
	})
}
