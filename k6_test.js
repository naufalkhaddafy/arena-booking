import http from 'k6/http';
import { check, sleep } from 'k6';

// Konfigurasi skenario load test
export const options = {
  stages: [
    { duration: '10s', target: 20 }, // Fase 1: Naik bertahap hingga 20 Virtual Users (VU) selama 10 detik
    { duration: '30s', target: 20 }, // Fase 2: Tahan di 20 VUs selama 30 detik
    { duration: '10s', target: 0 },  // Fase 3: Turun perlahan menjadi 0 VUs (Scale down)
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'], // 95% dari request harus selesai di bawah 500ms
    http_req_failed: ['rate<0.01'],   // Maksimal error rate adalah 1%
  },
};

const BASE_URL = 'http://localhost:3000/api/v1';

export default function () {
  // Test 1: Hit endpoint List Venues
  // Karena endpoint ini terintegrasi dengan Redis, response seharusnya sangat cepat
  const res = http.get(`${BASE_URL}/venues?page=1&limit=10`);

  // Validasi response dari API
  check(res, {
    'status is 200': (r) => r.status === 200,
    'response has venues array': (r) => r.json('data.venues') !== undefined,
  });

  // Jeda 1 detik antar request untuk mensimulasikan user nyata
  sleep(1);
}
