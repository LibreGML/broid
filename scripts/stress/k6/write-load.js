import http from 'k6/http';
import { check, sleep } from 'k6';
import { SharedArray } from 'k6/data';
import { Rate } from 'k6/metrics';

const failRate = new Rate('ugb_write_fail');
const base = (__ENV.BASE || 'http://127.0.0.1:8080').replace(/\/$/, '');
const trends = String(__ENV.TREND_IDS || __ENV.TREND_ID || '80').split(',').map((s) => s.trim()).filter(Boolean);
const rooms = String(__ENV.ROOM_IDS || __ENV.ROOM_ID || '').split(',').map((s) => s.trim()).filter(Boolean);
const vus = Number(__ENV.TARGET_VUS || 100);
const duration = __ENV.DURATION || '90s';

const tokens = new SharedArray('tokens', () => {
  if (__ENV.TOKEN_FILE) {
    const raw = open(__ENV.TOKEN_FILE);
    return raw.split(/\r?\n/).map((s) => s.trim()).filter(Boolean);
  }
  if (__ENV.TOKEN) {
    return [__ENV.TOKEN];
  }
  throw new Error('TOKEN or TOKEN_FILE required');
});

export const options = {
  scenarios: {
    writes: {
      executor: 'constant-vus',
      vus,
      duration,
      gracefulStop: '15s',
    },
  },
  thresholds: {
    ugb_write_fail: ['rate<0.005'],
    http_req_duration: ['p(95)<800'],
    http_req_failed: ['rate<0.005'],
  },
};

function hdr(token) {
  return {
    'X-Ugb-Stress': '1',
    Authorization: `Bearer ${token}`,
    'Content-Type': 'application/json',
  };
}

function okStatus(res) {
  return res.status >= 200 && res.status < 500;
}

export default function () {
  const token = tokens[(__VU - 1) % tokens.length];
  const headers = hdr(token);
  const trendId = trends[(__VU + __ITER) % trends.length];

  // 1) like / unlike（每 VU 固定 token，避免同用户并发撞唯一键）
  let res = http.post(`${base}/api/ugb/trends/${trendId}/like`, null, {
    headers,
    timeout: '15s',
    tags: { name: 'trend_like' },
  });
  let ok = check(res, { 'like ok': okStatus });
  failRate.add(!ok);

  res = http.del(`${base}/api/ugb/trends/${trendId}/like`, null, {
    headers,
    timeout: '15s',
    tags: { name: 'trend_unlike' },
  });
  ok = check(res, { 'unlike ok': okStatus });
  failRate.add(!ok);

  // 2) social / notices（低爆炸半径，可 restore）
  res = http.post(`${base}/api/ugb/social/visitors/read`, '{}', {
    headers,
    timeout: '15s',
    tags: { name: 'visitors_read' },
  });
  ok = check(res, { 'visitors read': okStatus });
  failRate.add(!ok);

  res = http.post(`${base}/api/ugb/user-notices/read-all`, '{}', {
    headers,
    timeout: '15s',
    tags: { name: 'notices_read' },
  });
  ok = check(res, { 'notices read': okStatus });
  failRate.add(!ok);

  // 3) room-visit 轮转
  if (rooms.length > 0) {
    const roomId = rooms[(__VU + __ITER) % rooms.length];
    res = http.post(
      `${base}/api/ugb/home/room-visit`,
      JSON.stringify({ roomId: String(roomId) }),
      { headers, timeout: '15s', tags: { name: 'room_visit' } },
    );
    ok = check(res, { 'room visit': okStatus });
    failRate.add(!ok);
  }

  sleep(0.08);
}
