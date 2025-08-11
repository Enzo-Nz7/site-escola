package main

import (
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// renderStaticPage renderiza as páginas estáticas simples.
func renderStaticPage(w http.ResponseWriter, page string) {
	files := []string{
		filepath.Join("templates", "layout.html"),
		filepath.Join("templates", "header.html"),
		filepath.Join("templates", "footer.html"),
		filepath.Join("templates", page),
	}

	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		http.Error(w, "Erro: Página não encontrada.", http.StatusNotFound)
		log.Println("Template não encontrado:", err)
		return
	}

	err = tmpl.ExecuteTemplate(w, "layout.html", nil)
	if err != nil {
		http.Error(w, "Erro ao renderizar a página.", http.StatusInternalServerError)
	}
}

// handleCourseDetail renderiza a página de detalhe de um curso.
func handleCourseDetail(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/cursos/")
	contentFile := filepath.Join("templates", "curso_"+slug+".html")

	if _, err := os.Stat(contentFile); os.IsNotExist(err) {
		http.NotFound(w, r)
		return
	}

	files := []string{
		filepath.Join("templates", "layout_curso.html"),
		filepath.Join("templates", "header.html"),
		filepath.Join("templates", "footer.html"),
		contentFile,
	}

	pageTitle := strings.ReplaceAll(slug, "_", " ")
	pageTitle = strings.ReplaceAll(pageTitle, "-", " ")
	pageTitle = strings.Title(pageTitle)

	data := struct{ Titulo string }{
		Titulo: pageTitle,
	}

	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		http.Error(w, "Erro ao carregar a página do curso.", http.StatusInternalServerError)
		log.Println("Erro ao analisar template de curso:", err)
		return
	}

	err = tmpl.ExecuteTemplate(w, "layout_curso", data)
	if err != nil {
		http.Error(w, "Erro ao renderizar a página do curso.", http.StatusInternalServerError)
		log.Println("Erro ao executar template de curso:", err)
	}
}

// --- FUNÇÃO PARA O FORMULÁRIO DE CONTATO ---
func handleContactForm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Erro ao analisar o formulário", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	email := r.FormValue("email")
	phone := r.FormValue("phone")
	interest := r.FormValue("interest") // ***** CORREÇÃO 1: Lendo o campo do curso *****
	message := r.FormValue("message")

	// --- CONFIGURAÇÃO DO EMAIL ---
	from := "siteetrr@gmail.com"
	password := "ofgx atcn eyqd broi"
	to := "enzolpires@gmail.com"

	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	// ***** CORREÇÃO 2: Adicionando o campo do curso ao corpo do email *****
	emailBody := fmt.Sprintf("From: %s\nTo: %s\nSubject: Nova Mensagem do Site da Escola\n\nNome: %s\nEmail: %s\nTelefone: %s\nCurso de Interesse: %s\nMensagem:\n%s", from, to, name, email, phone, interest, message)

	auth := smtp.PlainAuth("", from, password, smtpHost)
	err = smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, []byte(emailBody))
	if err != nil {
		log.Println("Erro ao enviar email:", err)
		http.Error(w, "Ocorreu um erro ao enviar sua mensagem.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/obrigado", http.StatusFound)
}

func main() {
	fs := http.FileServer(http.Dir("./public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { renderStaticPage(w, "index.html") })
	http.HandleFunc("/cursos", func(w http.ResponseWriter, r *http.Request) { renderStaticPage(w, "cursos.html") })
	http.HandleFunc("/duvidas", func(w http.ResponseWriter, r *http.Request) { renderStaticPage(w, "duvidas.html") })
	http.HandleFunc("/sobre", func(w http.ResponseWriter, r *http.Request) { renderStaticPage(w, "sobre.html") })
	http.HandleFunc("/termos", func(w http.ResponseWriter, r *http.Request) { renderStaticPage(w, "termos.html") })
	http.HandleFunc("/obrigado", func(w http.ResponseWriter, r *http.Request) { renderStaticPage(w, "obrigado.html") })

	http.HandleFunc("/cursos/", handleCourseDetail)

	http.HandleFunc("/enviar-contato", handleContactForm)

	fmt.Println("Servidor iniciado! Acesse em seu navegador: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
