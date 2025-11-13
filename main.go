package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	Port    = "3000"
	LogFile = "mensagens_twilio.log"
)

// handleWebhook recebe requisições POST da Twilio, armazena o payload e responde.
func handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido. Esperado: POST", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Erro ao processar o formulário", http.StatusBadRequest)
		return
	}

	payload := r.PostForm

	timestamp := time.Now().Format(time.RFC3339)

	logEntry := fmt.Sprintf("[%s] Recebido:\n%s\n---\n", timestamp, payload.Encode())

	err = appendToFile(LogFile, logEntry)
	if err != nil {
		log.Printf("ERRO ao salvar no arquivo: %v", err)
	} else {
		log.Printf("Mensagem recebida e salva de: %s", payload.Get("From"))
	}

	w.Header().Set("Content-Type", "text/xml")
	fmt.Fprintf(w, "<Response></Response>")
}

func handleLogFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método não permitido. Esperado: GET", http.StatusMethodNotAllowed)
		return
	}

	file, err := os.Open(LogFile)
	if err != nil {
		if os.IsNotExist(err) {
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "Nenhuma mensagem de log encontrada ainda.")
			return
		}
		log.Printf("ERRO ao abrir o arquivo: %v", err)
		http.Error(w, "Erro interno ao ler o log.", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", "text/plain")
	io.Copy(w, file) // Copia o conteúdo do arquivo diretamente para a resposta
}

// Função auxiliar para anexar dados ao arquivo de log
func appendToFile(filename string, data string) error {
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(data)
	return err
}

func main() {
	http.HandleFunc("/sms/inbound", handleWebhook) // Rota POST para a Twilio
	http.HandleFunc("/log", handleLogFile)         // Rota GET para consulta

	log.Printf("Servidor rodando na porta %s...", Port)
	log.Printf("Webhook POST: http://localhost:%s/sms/inbound", Port)
	log.Printf("Consulta GET: http://localhost:%s/log", Port)

	log.Fatal(http.ListenAndServe(":"+Port, nil))
}
