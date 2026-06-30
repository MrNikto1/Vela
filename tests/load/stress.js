import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

const errorRate = new Rate('errors');

export let options = {
  stages: [
    { duration: '30s', target: 50 },
    { duration: '1m', target: 200 },
    { duration: '30s', target: 500 },
    { duration: '1m', target: 500 },
    { duration: '30s', target: 0 },
  ],
  thresholds: {
    errors: ['rate<0.05'],
    http_req_duration: ['p(95)<2000', 'p(99)<5000'],
  },
};

const BASE = __ENV.BASE_URL || 'http://host.docker.internal:8080';
const AUTH_URL = __ENV.AUTH_URL || 'http://host.docker.internal:8081';

const credentials = { email: 'test@vela.com', password: 'test123' };

export default function () {
  let loginRes = http.post(`${AUTH_URL}/api/v1/auth/login`, JSON.stringify(credentials), {
    headers: { 'Content-Type': 'application/json' },
    tags: { endpoint: 'login' },
  });

  let ok = check(loginRes, { 'login 200': (r) => r.status === 200 });
  errorRate.add(!ok);
  if (!ok) { sleep(0.5); return; }

  let token = loginRes.json('token');

  let endpoints = [
    { url: `${BASE}/api/health`, method: 'GET', tag: 'gateway-health' },
    { url: `${AUTH_URL}/api/health`, method: 'GET', tag: 'auth-health' },
    { url: `${BASE}/api/v1/config`, method: 'GET', tag: 'config-list' },
  ];

  for (let ep of endpoints) {
    let res = http.request(ep.method, ep.url, null, {
      headers: token ? { 'Authorization': `Bearer ${token}` } : {},
      tags: { endpoint: ep.tag },
    });
    check(res, { [`${ep.tag} ok`]: (r) => r.status < 500 });
    errorRate.add(res.status >= 500);
  }

  sleep(0.3);
}
