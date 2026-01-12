package main

import (
    "html/template"
    "io"
    "log"
    "net/http"
    "os"
    "path/filepath"
)

type Photo struct {
    URL string
}

func main() {
    tmpl := template.Must(template.ParseFiles("index.gohtml"))

    // Главная страница
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        files, _ := os.ReadDir("uploads")
        var photos []Photo
        for _, f := range files {
            photos = append(photos, Photo{URL: "/uploads/" + f.Name()})
        }

        msg := ""
        if cookie, err := r.Cookie("upload_msg"); err == nil {
            msg = cookie.Value
            // очищаем cookie после показа
            http.SetCookie(w, &http.Cookie{Name: "upload_msg", Value: "", MaxAge: -1})
        }

        data := struct {
            Photos []Photo
            Msg    string
        }{photos, msg}

        tmpl.Execute(w, data)
    })

    // Обработка загрузки
    http.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Redirect(w, r, "/", http.StatusSeeOther)
            return
        }

        file, header, err := r.FormFile("photo")
        if err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        defer file.Close()

        dst, err := os.Create(filepath.Join("uploads", header.Filename))
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        defer dst.Close()

        io.Copy(dst, file)

        // куки с сообщением
        http.SetCookie(w, &http.Cookie{Name: "upload_msg", Value: "Фото успешно загружено!"})

        http.Redirect(w, r, "/", http.StatusSeeOther)
    })

    // Раздаём картинки
    http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

    log.Println("Server started at :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
