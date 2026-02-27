import { webcrypto } from 'node:crypto';
import { mkdir, writeFile } from 'node:fs/promises';
import path from 'node:path';

const subtle = webcrypto.subtle;
const encoder = new TextEncoder();

const password = 'compat-password-123';
const plaintext = Uint8Array.from([
  0x48, 0x65, 0x6c, 0x6c, 0x6f, 0x2c, 0x20, 0x47, 0x6f, 0x21, 0x00, 0x01, 0x02, 0x03, 0x10, 0x20,
  0x30, 0x40, 0x50, 0x60, 0x70, 0x7f, 0x80, 0x90, 0xa0, 0xb0, 0xc0, 0xd0, 0xe0, 0xf0,
]);

const keyBytes = Uint8Array.from(Array.from({ length: 32 }, (_, i) => i));
const keyData = Buffer.from(keyBytes).toString('base64');

const salt = hexToBytes('00112233445566778899aabbccddeeff');
const ivPassword = hexToBytes('0102030405060708090a0b0c');
const ivKeyfile = hexToBytes('0d0e0f101112131415161718');
const baseIVPassword = hexToBytes('1112131415161718191a1b1c');
const baseIVKeyfile = hexToBytes('2122232425262728292a2b2c');
const chunkSize = 8;

const standardPassword = await encryptStandardWithPassword(plaintext, password, salt, ivPassword);
const standardKeyfile = await encryptStandardWithKeyfile(plaintext, keyBytes, ivKeyfile);
const streamPassword = await encryptStreamWithPassword(
  plaintext,
  password,
  salt,
  baseIVPassword,
  chunkSize
);
const streamKeyfile = await encryptStreamWithKeyfile(plaintext, keyBytes, baseIVKeyfile, chunkSize);

const vectors = {
  version: 1,
  password,
  keyData,
  plaintextHex: bytesToHex(plaintext),
  fixed: {
    saltHex: bytesToHex(salt),
    ivPasswordHex: bytesToHex(ivPassword),
    ivKeyfileHex: bytesToHex(ivKeyfile),
    baseIVPasswordHex: bytesToHex(baseIVPassword),
    baseIVKeyfileHex: bytesToHex(baseIVKeyfile),
    chunkSize,
  },
  standard: {
    passwordHex: bytesToHex(standardPassword),
    keyfileHex: bytesToHex(standardKeyfile),
  },
  stream: {
    passwordHex: bytesToHex(streamPassword),
    keyfileHex: bytesToHex(streamKeyfile),
  },
};

const root = path.resolve(process.cwd());
const testdataDir = path.join(root, 'testdata');
await mkdir(testdataDir, { recursive: true });
await writeFile(path.join(testdataDir, 'browser_vectors.json'), JSON.stringify(vectors, null, 2));
console.log('Wrote testdata/browser_vectors.json');

async function encryptStandardWithPassword(data, pw, saltBytes, ivBytes) {
  const keyMaterial = await subtle.importKey('raw', encoder.encode(pw), 'PBKDF2', false, ['deriveKey']);
  const key = await subtle.deriveKey(
    { name: 'PBKDF2', salt: saltBytes, iterations: 100000, hash: 'SHA-256' },
    keyMaterial,
    { name: 'AES-GCM', length: 256 },
    false,
    ['encrypt']
  );
  const ciphertext = new Uint8Array(await subtle.encrypt({ name: 'AES-GCM', iv: ivBytes }, key, data));
  return concat(Uint8Array.of(0x01), saltBytes, ivBytes, ciphertext);
}

async function encryptStandardWithKeyfile(data, rawKey, ivBytes) {
  const key = await subtle.importKey('raw', rawKey, { name: 'AES-GCM', length: 256 }, false, ['encrypt']);
  const ciphertext = new Uint8Array(await subtle.encrypt({ name: 'AES-GCM', iv: ivBytes }, key, data));
  return concat(Uint8Array.of(0x02), ivBytes, ciphertext);
}

async function encryptStreamWithPassword(data, pw, saltBytes, baseIV, chunkSize) {
  const keyMaterial = await subtle.importKey('raw', encoder.encode(pw), 'PBKDF2', false, ['deriveKey']);
  const key = await subtle.deriveKey(
    { name: 'PBKDF2', salt: saltBytes, iterations: 100000, hash: 'SHA-256' },
    keyMaterial,
    { name: 'AES-GCM', length: 256 },
    false,
    ['encrypt']
  );
  const header = new Uint8Array(34);
  header[0] = 0x11;
  header[1] = 0x01;
  new DataView(header.buffer).setUint32(2, chunkSize, true);
  header.set(saltBytes, 6);
  header.set(baseIV, 22);

  const chunks = [];
  let chunkIndex = 0;
  for (let offset = 0; offset < data.length; offset += chunkSize) {
    const part = data.slice(offset, Math.min(offset + chunkSize, data.length));
    const iv = deriveChunkIV(baseIV, chunkIndex++);
    const encrypted = new Uint8Array(await subtle.encrypt({ name: 'AES-GCM', iv }, key, part));
    const lenPrefix = new Uint8Array(4);
    new DataView(lenPrefix.buffer).setUint32(0, encrypted.length, true);
    chunks.push(lenPrefix, encrypted);
  }

  return concat(header, ...chunks);
}

async function encryptStreamWithKeyfile(data, rawKey, baseIV, chunkSize) {
  const key = await subtle.importKey('raw', rawKey, { name: 'AES-GCM', length: 256 }, false, ['encrypt']);
  const header = new Uint8Array(18);
  header[0] = 0x12;
  header[1] = 0x01;
  new DataView(header.buffer).setUint32(2, chunkSize, true);
  header.set(baseIV, 6);

  const chunks = [];
  let chunkIndex = 0;
  for (let offset = 0; offset < data.length; offset += chunkSize) {
    const part = data.slice(offset, Math.min(offset + chunkSize, data.length));
    const iv = deriveChunkIV(baseIV, chunkIndex++);
    const encrypted = new Uint8Array(await subtle.encrypt({ name: 'AES-GCM', iv }, key, part));
    const lenPrefix = new Uint8Array(4);
    new DataView(lenPrefix.buffer).setUint32(0, encrypted.length, true);
    chunks.push(lenPrefix, encrypted);
  }

  return concat(header, ...chunks);
}

function deriveChunkIV(baseIV, chunkIndex) {
  const iv = new Uint8Array(baseIV);
  const view = new DataView(iv.buffer, iv.byteOffset, iv.byteLength);
  const current = view.getUint32(8, true);
  view.setUint32(8, current ^ chunkIndex, true);
  return iv;
}

function concat(...arrs) {
  const total = arrs.reduce((sum, a) => sum + a.length, 0);
  const out = new Uint8Array(total);
  let offset = 0;
  for (const a of arrs) {
    out.set(a, offset);
    offset += a.length;
  }
  return out;
}

function hexToBytes(hex) {
  return new Uint8Array(Buffer.from(hex, 'hex'));
}

function bytesToHex(bytes) {
  return Buffer.from(bytes).toString('hex');
}
