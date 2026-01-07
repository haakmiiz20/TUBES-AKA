package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

// Produk mewakili entitas barang
type Produk struct {
	Nama  string
	Harga int
}

// Hasil menyimpan data durasi untuk grafik
type Hasil struct {
	Metode string
	Waktu  int64
}

var (
	dataUtama []Produk
	riwayat   []Hasil
)

// --- ALGORITMA BUBBLE SORT ITERATIF ---
// T(n) = n(n-1)/2 -> O(n^2)
func bubbleSortIteratif(data []Produk, n int) {
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if data[j].Harga > data[j+1].Harga {
				temp := data[j]
				data[j] = data[j+1]
				data[j+1] = temp
			}
		}
	}
}

// --- ALGORITMA BUBBLE SORT REKURSIF MURNI ---
// Memiliki kompleksitas yang sama namun membebani Memory Stack
func bubbleSortRekursifMurni(data []Produk, n int) {
	if n <= 1 {
		return
	}
	scanDanSwapRekursif(data, n-1)
	bubbleSortRekursifMurni(data, n-1)
}

func scanDanSwapRekursif(data []Produk, n int) {
	if n == 0 {
		// basis rekursi
		return
	} else {
		if data[n-1].Harga > data[n].Harga {
			temp := data[n-1]
			data[n-1] = data[n]
			data[n] = temp
		}
		scanDanSwapRekursif(data, n-1)
	}
}

func main() {
	// Inisialisasi random seed
	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t, err := template.New("halaman").Parse(htmlTemplate)
		if err != nil {
			http.Error(w, "Gagal memuat template: "+err.Error(), 500)
			return
		}
		t.Execute(w, map[string]interface{}{"Data": dataUtama})
	})

	http.HandleFunc("/generate", func(w http.ResponseWriter, r *http.Request) {
		val := r.FormValue("jumlah")
		n, err := strconv.Atoi(val)
		if err != nil || n <= 0 {
			n = 10
		}
		
		// Batas aman rekursif agar tidak Stack Overflow di RAM standar
		if n > 2000 {
			n = 2000
		}

		dataUtama = make([]Produk, 0, n)
		barang := []string{"Laptop", "Smartphone", "Tablet", "Monitor", "Mouse", "Keyboard", "Speaker", "Kamera"}
		for i := 0; i < n; i++ {
			dataUtama = append(dataUtama, Produk{
				Nama:  fmt.Sprintf("%s-%d", barang[rand.Intn(len(barang))], rand.Intn(999)),
				Harga: (rand.Intn(90) + 10) * 100000,
			})
		}
		http.Redirect(w, r, "/", 303)
	})

	http.HandleFunc("/acak", func(w http.ResponseWriter, r *http.Request) {
		if len(dataUtama) > 0 {
			rand.Shuffle(len(dataUtama), func(i, j int) {
				dataUtama[i], dataUtama[j] = dataUtama[j], dataUtama[i]
			})
		}
		http.Redirect(w, r, "/", 303)
	})

	http.HandleFunc("/urutkan", func(w http.ResponseWriter, r *http.Request) {
		metode := r.URL.Query().Get("m")
		if len(dataUtama) == 0 {
			http.Redirect(w, r, "/", 303)
			return
		}

		n := len(dataUtama)
		temp := make([]Produk, n)
		copy(temp, dataUtama)

		mulai := time.Now()
		if metode == "Iteratif" {
			bubbleSortIteratif(temp, n)
		} else {
			bubbleSortRekursifMurni(temp, n)
		}
		durasi := time.Since(mulai).Nanoseconds()

		riwayat = append(riwayat, Hasil{Metode: metode, Waktu: durasi})
		dataUtama = temp 
		http.Redirect(w, r, "/", 303)
	})

	http.HandleFunc("/ambil-data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(riwayat)
	})

	http.HandleFunc("/hapus-tabel", func(w http.ResponseWriter, r *http.Request) {
		dataUtama = nil
		http.Redirect(w, r, "/", 303)
	})

	http.HandleFunc("/hapus-grafik", func(w http.ResponseWriter, r *http.Request) {
		riwayat = nil
		http.Redirect(w, r, "/", 303)
	})

	fmt.Println("Aplikasi berjalan di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Analisis Algoritma Bubble Sort</title>
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <style>
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background: #f1f5f9; color: #334155; padding: 20px; }
        .container { max-width: 900px; margin: auto; }
        .card { background: white; padding: 20px; border-radius: 12px; box-shadow: 0 4px 6px -1px rgba(0,0,0,0.1); margin-bottom: 20px; }
        .btn { padding: 10px 16px; border: none; border-radius: 6px; cursor: pointer; font-weight: 600; color: white; transition: 0.2s; }
        .btn-blue { background: #3b82f6; }
        .btn-green { background: #10b981; }
        .btn-orange { background: #f59e0b; }
        .btn-red { background: #ef4444; }
        .btn:hover { opacity: 0.9; }
        table { width: 100%; border-collapse: collapse; margin-top: 15px; }
        th, td { text-align: left; padding: 12px; border-bottom: 1px solid #e2e8f0; }
        th { background: #f8fafc; font-size: 0.85rem; color: #64748b; }
        .chart-box { height: 350px; margin-top: 15px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="card">
            <h2>📈 Grafik Performa (Line Chart)</h2>
            <p style="font-size: 0.9rem; color: #64748b;">Membandingkan Running Time (Nanodetik) antara Iteratif dan Rekursif.</p>
            <div style="margin: 15px 0;">
                <button onclick="location.href='/urutkan?m=Iteratif'" class="btn btn-green">Mulai Iteratif</button>
                <button onclick="location.href='/urutkan?m=Rekursif'" class="btn btn-orange">Mulai Rekursif</button>
                <button onclick="location.href='/hapus-grafik'" class="btn btn-red">Reset Grafik</button>
            </div>
            <div class="chart-box">
                <canvas id="myChart"></canvas>
            </div>
        </div>

        <div class="card">
            <h2>📦 Kelola Data</h2>
            <form action="/generate" style="display: flex; gap: 10px; margin-bottom: 20px;">
                <input name="jumlah" type="number" placeholder="Contoh: 500" required style="padding: 8px; border: 1px solid #cbd5e1; border-radius: 6px; width: 120px;">
                <button type="submit" class="btn btn-blue">1. Generate Data</button>
                <button type="button" onclick="location.href='/acak'" class="btn" style="background: #475569;">2. Acak Data</button>
            </form>
            <table>
                <thead>
                    <tr><th>Nama Produk</th><th>Harga</th></tr>
                </thead>
                <tbody>
                    {{range .Data}}
                    <tr><td>{{.Nama}}</td><td style="color:#10b981; font-weight:bold;">Rp {{.Harga}}</td></tr>
                    {{else}}
                    <tr><td colspan="2" style="text-align: center; padding: 20px; color: #94a3b8;">Belum ada data. Silakan generate.</td></tr>
                    {{end}}
                </tbody>
            </table>
        </div>
    </div>

    <script>
        fetch('/ambil-data')
            .then(res => res.json())
            .then(resData => {
                if (resData && resData.length > 0) {
                    const ctx = document.getElementById('myChart').getContext('2d');
                    new Chart(ctx, {
                        type: 'line',
                        data: {
                            labels: resData.map((_, i) => "Sesi " + (i + 1)),
                            datasets: [
                                {
                                    label: 'Iteratif (ns)',
                                    data: resData.map(d => d.Metode === 'Iteratif' ? d.Waktu : null),
                                    borderColor: '#10b981',
                                    tension: 0.4,
                                    spanGaps: true,
                                    pointRadius: 5
                                },
                                {
                                    label: 'Rekursif (ns)',
                                    data: resData.map(d => d.Metode === 'Rekursif' ? d.Waktu : null),
                                    borderColor: '#f59e0b',
                                    tension: 0.4,
                                    spanGaps: true,
                                    pointRadius: 5
                                }
                            ]
                        },
                        options: {
                            responsive: true,
                            maintainAspectRatio: false,
                            plugins: { legend: { position: 'bottom' } },
                            scales: { y: { beginAtZero: true } }
                        }
                    });
                }
            });
    </script>
</body>
</html>
`