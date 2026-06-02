# Backup and Incident Response

Dokumen ini melengkapi Batch 11 security hardening untuk MVP QUMRA.

## Backup

Jalankan backup PostgreSQL minimal harian untuk production sederhana.

```bash
mkdir -p backups
docker compose exec -T postgres pg_dump -U qumra -d qumra > backups/qumra-$(date +%Y%m%d).sql
```

Restore hanya dilakukan ke database kosong atau environment pemulihan yang jelas.

```bash
docker compose exec -T postgres psql -U qumra -d qumra < backups/qumra-YYYYMMDD.sql
```

Checklist:

- Backup tersimpan di luar volume container.
- Backup terenkripsi saat keluar dari server.
- Restore diuji minimal bulanan.
- Akses backup dibatasi ke admin teknis yang berwenang.

## Incident Response

Gunakan alur singkat ini saat terjadi akses ilegal, kebocoran data, defacement, perubahan QRIS tidak sah, atau checkout abuse.

1. Isolasi aplikasi atau endpoint terdampak.
2. Simpan log, audit log, dan snapshot database sebelum perubahan besar.
3. Rotasi `AUTH_TOKEN_SECRET`, password admin, password database, dan credential deployment.
4. Review audit log untuk login, QRIS, WhatsApp seller, produk, order, payment, dan settings.
5. Deploy versi bersih dan jalankan migration.
6. Restore data jika database rusak atau dimanipulasi.
7. Notifikasi pelanggan atau pihak terkait jika ada indikasi data pribadi terekspos.
8. Tambahkan regression test untuk akar masalah sebelum menutup insiden.

## Customer Data Removal

Untuk permintaan penghapusan data pelanggan:

- Verifikasi order code dan nomor WhatsApp pemohon.
- Jika order belum selesai, jelaskan data masih dibutuhkan untuk pemenuhan order.
- Jika order sudah selesai, hapus atau anonimkan nama, WhatsApp, alamat, dan catatan pelanggan sesuai kebutuhan operasional.
- Simpan jejak audit internal tanpa memasukkan data pribadi mentah.

