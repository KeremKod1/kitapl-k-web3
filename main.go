package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	_ "github.com/mattn/go-sqlite3"
)

type Kitap struct {
	ID          int    `json:"id"`
	Ad          string `json:"ad"`
	Yazar       string `json:"yazar"`
	Yayinevi    string `json:"yayinevi"`
	SayfaSayisi int    `json:"sayfa_sayisi"`
	Notlar      string `json:"notlar,omitempty"`
}

var db *sql.DB

func initVeritabani() {
	var err error
	db, err = sql.Open("sqlite3", "kitaplar.db")
	if err != nil {
		log.Fatal("Veritabanı açılamadı:", err)
	}

	sorgu := `
	CREATE TABLE IF NOT EXISTS kitaplar (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ad TEXT,
		yazar TEXT,
		yayinevi TEXT,
		sayfa_sayisi INTEGER,
		notlar TEXT
	);`
	_, err = db.Exec(sorgu)
	if err != nil {
		log.Fatal("Tablo oluşturulamadı:", err)
	}
}

func main() {
	initVeritabani()

	http.HandleFunc("/ekle", kitapEkleHandler)
	http.HandleFunc("/listele", kitapListeleHandler)
	http.HandleFunc("/duzenle", kitapDuzenleHandler)
	http.HandleFunc("/sil", kitapSilHandler)

	fmt.Println("Sunucu başlatıldı: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func kitapEkleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Sadece POST isteklerine izin verilir", http.StatusMethodNotAllowed)
		return
	}

	var yeniKitap Kitap
	err := json.NewDecoder(r.Body).Decode(&yeniKitap)
	if err != nil {
		http.Error(w, "Geçersiz veri", http.StatusBadRequest)
		return
	}

	sonuc, err := db.Exec(`INSERT INTO kitaplar (ad, yazar, yayinevi, sayfa_sayisi, notlar) VALUES (?, ?, ?, ?, ?)`,
		yeniKitap.Ad, yeniKitap.Yazar, yeniKitap.Yayinevi, yeniKitap.SayfaSayisi, yeniKitap.Notlar)
	if err != nil {
		http.Error(w, "Veritabanına eklenemedi", http.StatusInternalServerError)
		return
	}

	id, _ := sonuc.LastInsertId()
	yeniKitap.ID = int(id)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(yeniKitap)
}

func kitapListeleHandler(w http.ResponseWriter, r *http.Request) {
	satirlar, err := db.Query("SELECT id, ad, yazar, yayinevi, sayfa_sayisi, notlar FROM kitaplar")
	if err != nil {
		http.Error(w, "Veritabanı hatası", http.StatusInternalServerError)
		return
	}
	defer satirlar.Close()

	var kitaplar []Kitap
	for satirlar.Next() {
		var k Kitap
		err := satirlar.Scan(&k.ID, &k.Ad, &k.Yazar, &k.Yayinevi, &k.SayfaSayisi, &k.Notlar)
		if err == nil {
			kitaplar = append(kitaplar, k)
		}
	}

	json.NewEncoder(w).Encode(kitaplar)
}

func kitapDuzenleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Sadece PUT isteklerine izin verilir", http.StatusMethodNotAllowed)
		return
	}

	var guncel Kitap
	err := json.NewDecoder(r.Body).Decode(&guncel)
	if err != nil {
		http.Error(w, "Geçersiz veri", http.StatusBadRequest)
		return
	}

	_, err = db.Exec(`UPDATE kitaplar SET ad = ?, yazar = ?, yayinevi = ?, sayfa_sayisi = ?, notlar = ? WHERE id = ?`,
		guncel.Ad, guncel.Yazar, guncel.Yayinevi, guncel.SayfaSayisi, guncel.Notlar, guncel.ID)
	if err != nil {
		http.Error(w, "Güncellenemedi", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(guncel)
}

func kitapSilHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Sadece DELETE isteklerine izin verilir", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Geçersiz id", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("DELETE FROM kitaplar WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Silinemedi", http.StatusInternalServerError)
		return
	}

	fmt.Fprint(w, "Kitap silindi")
}
