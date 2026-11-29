import http from 'k6/http';
import { check, fail } from 'k6';
import { SharedArray } from 'k6/data';

const BASE = __ENV.BASE_URL || 'http://nginx';
const PROFILE = __ENV.PROFILE || 'pilot';

// Danh sach uuid that lay tu DB (xuat bang psql, xem huong dan)
const uuids = new SharedArray('uuids', function () {
  return JSON.parse(open('/scripts/uuids.json'));
});

const RATE = parseInt(__ENV.RATE || '400', 10);

export const options = {
  scenarios: {
    warmup: {
      executor: 'ramping-arrival-rate',
      exec: 'default',
      startRate: 10,
      timeUnit: '1s',
      preAllocatedVUs: 100,
      maxVUs: 300,
      stages: [
        { target: 300, duration: '30s' },
      ],
      gracefulStop: '0s',
    },

    steady: {
      executor: 'constant-arrival-rate',
      exec: 'default',
      startTime: '30s',
      rate: RATE,
      timeUnit: '1s',
      duration: '180s',
      preAllocatedVUs: 300,
      maxVUs: 1500,
      gracefulStop: '30s',
    },
  },

  thresholds: {
    'http_req_failed{scenario:steady}': ['rate<0.01'],
    'http_req_duration{scenario:steady,endpoint:list_hot}': ['p(95)<300'],
    'http_req_duration{scenario:steady,endpoint:list_cold}': ['p(95)<500'],
    'http_req_duration{scenario:steady,endpoint:user_by_uuid}': ['p(95)<300'],
    'dropped_iterations{scenario:steady}': [`count<${RATE * 180 * 0.01}`],
  },
};
export function setup() {
  const res = http.post(
    `${BASE}/api/v1/auth/login`,
    JSON.stringify({ email: __ENV.TEST_EMAIL, password: __ENV.TEST_PASSWORD }),
    { headers: { 'Content-Type': 'application/json', 'X-Api-Key': __ENV.API_KEY } }
  );
  if (res.status !== 200) {
    fail('login that bai, status = ' + res.status);
  }
  // Token song 15 phut, nen 1 lan chay khong duoc dai hon ~12 phut
  return { token: res.json('data.access_token') };
}

export default function (data) {
  const headers = {
    'X-Api-Key': __ENV.API_KEY,
    Authorization: 'Bearer ' + data.token,
  };

  const r = Math.random();
  let url;
  let name;

  if (r < 0.5) {
    // 50%: danh sach, vai trang dau (hau het trung cache Redis 10s)
    const page = 1 + Math.floor(Math.random() * 5);
    url = `${BASE}/api/v1/users?page=${page}&limit=15`;
    name = 'list_hot';
  } else if (r < 0.7) {
    // 20%: danh sach, trang ngau nhien (thuong khong co cache -> cham DB)
    const page = 1 + Math.floor(Math.random() * 3000);
    url = `${BASE}/api/v1/users?page=${page}&limit=15`;
    name = 'list_cold';
  } else {
    // 30%: lay 1 user theo uuid
    const id = uuids[Math.floor(Math.random() * uuids.length)];
    url = `${BASE}/api/v1/users/${id}`;
    name = 'user_by_uuid';
  }

  const res = http.get(url, { headers: headers, tags: { endpoint: name } });
  check(res, { 'status 200': (x) => x.status === 200 });
}



