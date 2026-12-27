## Anggota
Fadel Muhammad Fabiansyah dan Abisali Raffa Friandika

# rental kasir mobil-bojongsantos
Program berbasis antarmuka baris perintah (CLI) yang ditulis menggunakan bahasa Go untuk mengelola proses pencatatan sewa kendaraan secara sederhana. Aplikasi ini hanya mengandalkan paket standar `fmt` tanpa tambahan *array* atau *library* pihak ketiga.

## Gambaran Fitur
- **Kategori Armada & Tarif Harian**
  - **SUV** (Pajero, Fortuner): Rp650.000/hari
  - **MPV** (Avanza, Innova): Rp500.000/hari
  - **SPORT** (Porsche, BMW): Rp900.000/hari
- **Multi-Unit & Multi-Pelanggan:** Mendukung pemesanan beberapa mobil dalam satu transaksi serta pergantian sesi pelanggan baru dengan akumulasi biaya yang otomatis di-reset.
- **Validasi Input Berulang:** Daftar armada akan ditampilkan ulang apabila nama mobil tidak sesuai, dan konfirmasi lanjut/selesai (`y`/`n`) terus meminta masukan hingga karakter yang dimasukkan valid.
- **Potongan Harga Otomatis:** Penyewaan lebih dari 3 hari langsung memperoleh diskon 10% yang dihitung dengan presisi desimal (`float64`).
- **Penanganan Durasi Sewa:** Masukan lama sewa nol atau negatif akan ditolak dan dilewati tanpa menghentikan jalannya transaksi unit lain.

## Cara Menjalankan
1. Pastikan Go sudah terpasang di perangkat.
2. Jalankan perintah berikut melalui terminal di folder proyek:
   ```bash
   go run "mobil-bojongsantos.go"
