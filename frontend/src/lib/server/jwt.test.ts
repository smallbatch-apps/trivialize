import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHmac } from 'node:crypto';
import { verifyJwt } from './jwt.ts';

const SECRET = 'test-secret';
const NOW = 1_800_000_000_000;

function encode(value: unknown) {
  return Buffer.from(JSON.stringify(value)).toString('base64url');
}

function sign(payload: object, { secret = SECRET, alg = 'HS256' } = {}) {
  const head = encode({ alg, typ: 'JWT' });
  const body = encode(payload);
  const signature = createHmac('sha256', secret).update(`${head}.${body}`).digest('base64url');
  return `${head}.${body}.${signature}`;
}

const valid = { email: 'quizmaster@example.com', company_id: 'c1', exp: NOW / 1000 + 3600 };

test('accepts a correctly signed, unexpired token', () => {
  assert.deepEqual(verifyJwt(sign(valid), SECRET, NOW), valid);
});

test('rejects a token signed with another secret', () => {
  assert.equal(verifyJwt(sign(valid, { secret: 'other' }), SECRET, NOW), null);
});

test('rejects a forged payload on a real signature', () => {
  const [head, , signature] = sign(valid).split('.');
  const forged = `${head}.${encode({ ...valid, email: 'attacker@example.com' })}.${signature}`;
  assert.equal(verifyJwt(forged, SECRET, NOW), null);
});

test('rejects unsigned and non-HS256 tokens', () => {
  assert.equal(verifyJwt(`${encode({ alg: 'none' })}.${encode(valid)}.`, SECRET, NOW), null);
  assert.equal(verifyJwt(sign(valid, { alg: 'HS512' }), SECRET, NOW), null);
});

test('rejects expired tokens and tokens without an expiry', () => {
  assert.equal(verifyJwt(sign({ ...valid, exp: NOW / 1000 - 1 }), SECRET, NOW), null);
  assert.equal(verifyJwt(sign({ email: valid.email }), SECRET, NOW), null);
});

test('rejects malformed tokens and an empty secret', () => {
  assert.equal(verifyJwt('not-a-jwt', SECRET, NOW), null);
  assert.equal(verifyJwt('a.b.c', SECRET, NOW), null);
  assert.equal(verifyJwt(sign(valid, { secret: '' }), '', NOW), null);
});
