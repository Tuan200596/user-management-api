import http from 'k6/http';
import { check, fail } from 'k6';

const BASE = __ENV.BASE_URL || 'http://nginx';
const RATE = parseInt(__ENV.RATE || '100', 10);
const LIMIT = parseInt(__ENV.LIMIT || '15', 10);

export const options = {
  scenarios: {
    keyset: {
      executor: 'constant-arrival-rate',
      rate: RATE,
      timeUnit: '1s',
      duration: '60s',
      preAllocatedVUs: 100,
      maxVUs: 500,
      gracefulStop: '10s',
    },
  },
  thresholds: {
    'http_req_failed{endpoint:keyset}': ['rate<0.01'],
    'http_req_duration{endpoint:keyset}': ['p(95)<300'],
    'dropped_iterations': ['count<60'],
  },
};

export function setup() {
  const res = http.post(
    `${BASE}/api/v1/auth/login`,
    JSON.stringify({
      email: __ENV.TEST_EMAIL,
      password: __ENV.TEST_PASSWORD,
    }),
    {
      headers: {
        'Content-Type': 'application/json',
        'X-Api-Key': __ENV.API_KEY,
      },
    }
  );

  if (res.status !== 200) {
    fail(`Login failed: HTTP ${res.status}`);
  }

  const token = res.json('data.access_token');
  if (!token) fail('Login response has no access token');

  return { token };
}

export default function (data) {
  const headers = {
    'X-Api-Key': __ENV.API_KEY,
    Authorization: `Bearer ${data.token}`,
  };

  // Mỗi iteration bắt đầu từ trang đầu.
  // Benchmark latency endpoint, không đo chuỗi phân trang tuần tự.
  const res = http.get(
    `${BASE}/api/v1/users/keyset?limit=${LIMIT}`,
    { headers, tags: { endpoint: 'keyset' } }
  );

  check(res, {
    'keyset HTTP 200': (r) => r.status === 200,
    'keyset response has data': (r) => {
      try {
        const body = r.json();
        return body.data && Array.isArray(body.data.data);
      } catch (_) {
        return false;
      }
    },
  });
}

