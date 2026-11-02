import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

const failRate = new Rate('ugb_fail_rate');
const base = (__ENV.BASE || 'http://127.0.0.1:8080').replace(/\/$/, '');
const path = __ENV.K6_HTTP_PATH || '/ready';
const token = __ENV.TOKEN || '';
const holdSec = Number(__ENV.HOLD_SEC || 2);
const target = Number(__ENV.TARGET_VUS || 1000);

export const options = {
  scenarios: {
    hold: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '20s', target: Math.min(target, Math.ceil(target * 0.2)) },
        { duration: '30s', target: target },
        { duration: String(__ENV.HOLD_DURATION || '60s'), target: target },
        { duration: '20s', target: 0 },
      ],
      gracefulRampDown: '20s',
    },
  },
  thresholds: {
    ugb_fail_rate: ['rate<0.005'],
    http_req_duration: ['p(95)<300'],
    http_req_failed: ['rate<0.005'],
  },
};

export default function () {
  const headers = { 'X-Ugb-Stress': '1' };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  const res = http.get(`${base}${path}`, {
    headers,
    timeout: '15s',
    tags: { name: path },
  });
  const ok = check(res, {
    'status 2xx/3xx': (r) => r.status >= 200 && r.status < 400,
  });
  failRate.add(!ok);
  sleep(holdSec);
}
