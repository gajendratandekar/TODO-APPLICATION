// Shared by the three load test scripts.
import http from 'k6/http';
import { check, fail } from 'k6';

export const AUTH = 'http://localhost:8081';
export const TODO = 'http://localhost:8082';
export const PASSWORD = 'password123';

// Request settings: JSON body, a "service" tag, and the token if there is one.
export function params(service, token) {
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;
  return { headers, tags: { service } };
}

// Reads one value from a JSON answer. Gives undefined, and no crash, when the
// answer is not JSON, so that the check fails instead of being skipped.
export function field(res, name) {
  try {
    return res.json(name);
  } catch (e) {
    return undefined;
  }
}

function noPassword(res) {
  return field(res, 'password') === undefined && field(res, 'password_hash') === undefined;
}

// Registers a new user and logs in. The response body is never printed.
export function newUser(name) {
  const email = `${name}-${Date.now()}-${Math.floor(Math.random() * 1e9)}@example.com`;
  const body = JSON.stringify({ email, password: PASSWORD });

  const registered = http.post(`${AUTH}/v1/auth/register`, body, params('auth'));
  const id = field(registered, 'id');
  if (registered.status !== 201 || !id) fail(`setup: register gave status ${registered.status}`);

  const res = http.post(`${AUTH}/v1/auth/login`, body, params('auth'));
  const token = field(res, 'access_token');
  if (res.status !== 200 || !token) fail(`setup: login gave status ${res.status}`);

  check(registered, { 'register: no password in the answer': noPassword });
  check(res, {
    'login: no password in the answer': noPassword,
    'login: token_type is Bearer': (r) => field(r, 'token_type') === 'Bearer',
  });
  return { id, email, token };
}
