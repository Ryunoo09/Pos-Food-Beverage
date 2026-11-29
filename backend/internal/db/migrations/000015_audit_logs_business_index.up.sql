-- Halaman audit selalu memfilter business_id lalu mengurutkan waktu terbaru.
-- Tanpa indeks ini query menjadi full scan + sort begitu tabel tumbuh.
CREATE INDEX idx_audit_logs_business ON audit_logs (business_id, occurred_at DESC, id DESC);