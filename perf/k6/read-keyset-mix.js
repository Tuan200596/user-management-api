
import http from 'k6/http';
import { check, fail } from 'k6';
import { SharedArray } from 'k6/data';

const BASE = __ENV.BASE_URL || 'http://nginx';
const RATE = parseInt(__ENV.RATE || '500', 10);

const uuids = new SharedArray('uuids', function () {
  return JSON.parse(open('/scripts/uuids.json'));
});

const cursors = new SharedArray('keyset-cursors', function () {
  return JSON.parse(open('/scripts/cursors.json'));
});

export const options = {
  summaryTrendStats: [
    'avg',
    'min',
    'med',
    'max',
    'p(90)',
    'p(95)',
    'p(99)',
  ],

  scenarios: {
    read_mix: {
      executor: 'ramping-arrival-rate',
      startRate: 10,
      timeUnit: '1s',
      preAllocatedVUs: 300,
      maxVUs: 1500,

      stages: [
        { target: RATE, duration: '30s' },
        { target: RATE, duration: '150s' },
      ],

      gracefulStop: '30s',
    },
  },

  thresholds: {
    http_req_failed: ['rate<0.01'],
    checks: ['rate>0.99'],
    dropped_iterations: ['count<100'],

    'http_req_duration{endpoint:list_hot}': [
      'p(95)<300',
    ],

    'http_req_duration{endpoint:list_cold}': [
      'p(95)<500',
    ],

    'http_req_duration{endpoint:user_by_uuid}': [
      'p(95)<300',
    ],
  },
};

export function setup() {
  if (uuids.length === 0 || cursors.length === 0) {
    fail('Benchmark datasets must not be empty');
  }

  if (!__ENV.API_KEY ||
      !__ENV.TEST_EMAIL ||
      !__ENV.TEST_PASSWORD) {
    fail('Missing benchmark environment variables');
  }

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
      timeout: '10s',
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
  const headers = {
    'X-Api-Key': __ENV.API_KEY,
    Authorization: `Bearer ${data.token}`,
  };

  const r = Math.random();

  let url;
  let name;
  let isList = false;

  if (r < 0.5) {
    // 50%: repeated first-page reads.
    url =
      `${BASE}/api/v1/users` +
      '?limit=15&order_by=user_created_at&sort=desc';

    name = 'list_hot';
    isList = true;

  } else if (r < 0.8) {
    // 30%: user lookup by UUID.
    const id = uuids[
      Math.floor(Math.random() * uuids.length)
    ];

    url = `${BASE}/api/v1/users/${id}`;
    name = 'user_by_uuid';

  } else {
    // 20%: random keyset cursor reads.
    const cursor = cursors[
      Math.floor(Math.random() * cursors.length)
    ];

    url =
      `${BASE}/api/v1/users` +
      '?limit=15&order_by=user_created_at&sort=desc' +
      `&cursor_created_at=${encodeURIComponent(cursor.cursor_created_at)}` +
      `&cursor_user_id=${cursor.cursor_user_id}`;

    name = 'list_cold';
    isList = true;
  }

  if (!url) {
    fail('Invalid benchmark URL');
  }

  const res = http.get(url, {
    headers,
    timeout: '10s',
    tags: {
      endpoint: name,
      name: name,
    },
  });

  const checks = {
    'HTTP 200': (response) =>
      response.status === 200,
  };

  if (isList) {
    checks['list contains users array'] = (response) => {
      try {
        const body = response.json();

        return body.data &&
          Array.isArray(body.data.data) &&
          body.data.data.length > 0;
      } catch (_) {
        return false;
      }
    };
  }

  check(res, checks);
}
