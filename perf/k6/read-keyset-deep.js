import http from 'k6/http';
import { check, fail } from 'k6';

const BASE = __ENV.BASE_URL || 'http://nginx';
const RATE = parseInt(__ENV.RATE || '100', 10);

export const options = {
  scenarios: {
    deep_pagination: {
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
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<300'],
    dropped_iterations: ['count<60'],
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

  if (!token) {
    fail('Login response has no access token');
  }

  return { token };
}

export default function (data) {
  const res = http.get(
    `${BASE}/api/v1/users/keyset?limit=15&cursor_created_at=2026-10-10T15%3A01%3A09.144392Z&cursor_user_id=20002`,
    {
      headers: {
        'X-Api-Key': __ENV.API_KEY,
        Authorization: `Bearer ${data.token}`,
      },
      tags: {
        endpoint: 'keyset_deep',
      },
    }
  );

  check(res, {
    'HTTP 200': (r) => r.status === 200,

    '15 users returned': (r) => {
      try {
        const body = r.json();
        return body.data &&
          Array.isArray(body.data.data) &&
          body.data.data.length === 15;
      } catch (_) {
        return false;
      }
    },

    'first user correct': (r) => {
      try {
        const body = r.json();
        return body.data &&
          body.data.data &&
          body.data.data[0] &&
          body.data.data[0].email_address === 'user20000@perf.test';
      } catch (_) {
        return false;
      }
    },
  });
}