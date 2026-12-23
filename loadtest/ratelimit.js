// One user sends more requests than allowed and must get 429.
import http from 'k6/http';
import { check } from 'k6';
import { Counter } from 'k6/metrics';
import { TODO, params, field, newUser } from './lib.js';

const LIMIT = 60; // requests per minute for one user
const REQUESTS = 70;

const blocked = new Counter('blocked_requests');

export const options = {
  scenarios: {
    burst: { executor: 'per-vu-iterations', vus: 1, iterations: 1, maxDuration: '30s' },
  },
  thresholds: {
    checks: ['rate==1'],
    // Fails the run if no request, or not every extra request, is blocked.
    blocked_requests: [`count==${REQUESTS - LIMIT}`],
  },
};

// A new user, so that the minute starts with the first request below.
export function setup() {
  return newUser('ratelimit').token;
}

export default function (token) {
  const p = params('todo', token);
  for (let i = 1; i <= REQUESTS; i++) {
    const res = http.get(`${TODO}/v1/todos`, p);
    if (res.status === 429) blocked.add(1);

    if (i <= LIMIT) {
      check(res, { 'within the limit: 200': (r) => r.status === 200 });
    } else {
      check(res, {
        'over the limit: 429': (r) => r.status === 429,
        'over the limit: rate_limited': (r) => field(r, 'error.code') === 'rate_limited',
        'over the limit: Retry-After': (r) => Number(r.headers['Retry-After']) > 0,
      });
    }
  }
}
