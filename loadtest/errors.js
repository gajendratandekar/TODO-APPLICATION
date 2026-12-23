// Sends wrong requests and checks that each one gets the right error.
import http from 'k6/http';
import { check, fail, sleep } from 'k6';
import { AUTH, TODO, PASSWORD, params, field, newUser } from './lib.js';

const VUS = 5;

export const options = {
  vus: VUS,
  duration: '30s',
  thresholds: {
    checks: ['rate==1'],
  },
};

function createTodo(token) {
  const res = http.post(`${TODO}/v1/todos`, JSON.stringify({ title: 'Private task' }), params('todo', token));
  const id = field(res, 'id');
  if (res.status !== 201 || !id) fail(`setup: create todo gave status ${res.status} and no usable id`);
  return id;
}

// One user with one todo for each virtual user, and one todo of somebody else.
export function setup() {
  const users = Array.from({ length: VUS }, () => {
    const user = newUser('errors');
    return { ...user, todoId: createTodo(user.token) };
  });
  return { users, othersTodoId: createTodo(newUser('errors-other').token) };
}

function wantError(name, res, status, code) {
  check(res, {
    [`${name}: ${status}`]: (r) => r.status === status,
    [`${name}: ${code}`]: (r) => field(r, 'error.code') === code,
  });
}

export default function ({ users, othersTodoId }) {
  const user = users[__VU - 1];
  const auth = params('auth');
  const todo = params('todo', user.token);
  const one = (id) => `${TODO}/v1/todos/${id}`;
  const named = { ...todo, tags: { ...todo.tags, name: one('{id}') } };
  const json = JSON.stringify;

  wantError('register twice',
    http.post(`${AUTH}/v1/auth/register`, json({ email: user.email, password: PASSWORD }), auth),
    409, 'email_already_exists');
  wantError('register bad input',
    http.post(`${AUTH}/v1/auth/register`, json({ email: 'not-an-email', password: '123' }), auth),
    400, 'validation_error');
  wantError('wrong password',
    http.post(`${AUTH}/v1/auth/login`, json({ email: user.email, password: 'wrongpassword' }), auth),
    401, 'invalid_credentials');

  // The next 4 requests count towards this user's rate limit.
  wantError('empty title',
    http.post(`${TODO}/v1/todos`, json({ title: '   ' }), todo),
    400, 'validation_error');
  wantError('invalid status',
    http.patch(one(user.todoId), json({ status: 'invalid_status' }), named),
    400, 'validation_error');
  wantError('unknown todo',
    http.get(one('non-existent-id'), named),
    404, 'todo_not_found');
  wantError("another user's todo",
    http.get(one(othersTodoId), named),
    404, 'todo_not_found');

  wantError('no token',
    http.get(`${TODO}/v1/todos`, params('todo')),
    401, 'unauthorized');

  // At most 10 rounds in 30 seconds: 41 requests per user, under the limit of 60.
  sleep(3);
}
