import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

const errorRate = new Rate('errors');

const BASE = __ENV.BASE_URL || 'http://localhost:8080';
const AUTH_URL = __ENV.AUTH_URL || 'http://localhost:8081';

export let options = {
  stages: [
    { duration: '10s', target: 5 },
    { duration: '20s', target: 20 },
    { duration: '10s', target: 0 },
  ],
  thresholds: {
    errors: ['rate<0.1'],
    http_req_duration: ['p(95)<500'],
  },
};

function getEmail(vu) { return `loadtest_${vu}@vela.com`; }
const password = 'TestPass123!';

export function setup() {
  let users = [];
  for (let i = 0; i < 20; i++) {
    let email = getEmail(i);
    http.post(`${AUTH_URL}/api/v1/auth/register`, JSON.stringify({
      email, password, displayName: `User ${i}`, username: `loadtest_u${i}`,
    }), { headers: { 'Content-Type': 'application/json' } });
    users.push({ email, password });
  }
  return users;
}

export default function (users) {
  const user = users[__VU % users.length];

  let loginRes = http.post(`${AUTH_URL}/api/v1/auth/login`, JSON.stringify({
    email: user.email,
    password: user.password,
  }), { headers: { 'Content-Type': 'application/json' } });

  let ok = check(loginRes, { 'login 200': (r) => r.status === 200 });
  errorRate.add(!ok);
  if (!ok) { sleep(1); return; }

  let token = loginRes.json('token');

  let gwRes = http.get(`${BASE}/api/v1/config`, {
    headers: { 'Authorization': `Bearer ${token}` },
  });
  ok = check(gwRes, { 'gateway proxy ok': (r) => r.status < 500 });
  errorRate.add(!ok);

  let healthRes = http.get(`${AUTH_URL}/api/health`);
  check(healthRes, { 'health ok': (r) => r.status === 200 });

  sleep(1);
}
