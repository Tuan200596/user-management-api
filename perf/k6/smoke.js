import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE = __ENV.BASE_URL || 'http://localhost:8080';
const baseHeaders = { 'Content-Type': 'application/json', 'X-Api-Key': __ENV.API_KEY };

export const options = {
  vus: 1,
  iterations: 5,
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<1000'],
  },
};

export default function () {
  const login = http.post(
    `${BASE}/api/v1/auth/login`,
    JSON.stringify({ email: __ENV.TEST_EMAIL, password: __ENV.TEST_PASSWORD }),
    { headers: baseHeaders }
  );
  check(login, { 'login 200': (r) => r.status === 200 });

  // Chỉnh lại theo đúng response login của bạn
  let token = '';
  try {
    const b = login.json();
    token = b.access_token || (b.data && b.data.access_token) || '';
  } catch (e) {}
  check(token, { 'có access token': (t) => t !== '' });

  const list = http.get(`${BASE}/api/v1/users`, {
  headers: Object.assign({}, baseHeaders, { Authorization: `Bearer ${token}` }),
  });
  check(list, { 'list users 200': (r) => r.status === 200 });

  sleep(1);
}
