// Create, list, read, update and delete todos.
import http from 'k6/http';
import { check, sleep } from 'k6';
import { AUTH, TODO, params, field, newUser } from './lib.js';

const VUS = 5;

export const options = {
  vus: VUS,
  duration: '30s',
  thresholds: {
    checks: ['rate==1'],
    'http_req_duration{service:todo}': ['p(95)<500'],
  },
};

// One user for each virtual user.
export function setup() {
  return Array.from({ length: VUS }, () => newUser('crud'));
}

export default function (users) {
  const user = users[__VU - 1];
  const p = params('todo', user.token);

  check(http.get(`${AUTH}/health`, params('auth')), { 'auth health: 200': (r) => r.status === 200 });
  check(http.get(`${TODO}/health`, params('todo')), { 'todo health: 200': (r) => r.status === 200 });

  const created = http.post(`${TODO}/v1/todos`, JSON.stringify({ title: 'Load test task' }), p);
  const id = field(created, 'id');
  const ok = check(created, {
    'create: 201': (r) => r.status === 201,
    'create: has an id': () => Boolean(id),
  });

  if (ok) {
    // All todo addresses with an id count as one name in the k6 results.
    const one = { ...p, tags: { ...p.tags, name: `${TODO}/v1/todos/{id}` } };
    const url = `${TODO}/v1/todos/${id}`;

    check(http.get(`${TODO}/v1/todos`, p), {
      'list: 200': (r) => r.status === 200,
      'list: has the new todo': (r) => (field(r, '#.id') || []).includes(id),
      'list: only my todos': (r) => (field(r, '#.user_id') || []).every((owner) => owner === user.id),
    });
    check(http.get(url, one), {
      'read: 200': (r) => r.status === 200,
      'read: right title': (r) => field(r, 'title') === 'Load test task',
    });
    const change = JSON.stringify({ title: 'Load test done', status: 'completed' });
    check(http.patch(url, change, one), {
      'update: 200': (r) => r.status === 200,
      'update: new title': (r) => field(r, 'title') === 'Load test done',
      'update: completed': (r) => field(r, 'status') === 'completed',
    });
    check(http.del(url, null, one), {
      'delete: 204': (r) => r.status === 204,
    });
    check(http.get(url, one), {
      'read deleted: 404': (r) => r.status === 404,
      'read deleted: todo_not_found': (r) => field(r, 'error.code') === 'todo_not_found',
    });
  }

  // 6 limited requests every 4 seconds is at most 48 per user in 30 seconds,
  // under the limit of 60 per minute. /health is not limited. The pause also
  // applies when create fails.
  sleep(4);
}
