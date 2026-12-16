#!/usr/bin/env node
'use strict';

const { spawn } = require('node:child_process');
const { constants } = require('node:os');
const { name, version, optionalDependencies } = require('./package.json');

const platform = `${process.platform}-${process.arch}`;
const native = `${name}-${platform}`;
if (!optionalDependencies[native]) {
  console.error(`qlink: unsupported platform ${platform}`);
  process.exit(1);
}

let executable;
try {
  executable = require.resolve(native);
} catch (error) {
  if (error.code !== 'MODULE_NOT_FOUND') throw error;
  console.error(`qlink: missing ${native}@${version}. Install with npm --include=optional. Linux requires glibc.`);
  process.exit(1);
}

const child = spawn(executable, process.argv.slice(2), { stdio: 'inherit' });
child.on('error', (error) => {
  console.error(`qlink: ${error.message}`);
  process.exitCode = 1;
});
for (const signal of ['SIGINT', 'SIGTERM', 'SIGHUP']) {
  process.on(signal, () => child.kill(signal));
}
child.on('exit', (code, signal) => {
  process.exitCode = code ?? 128 + constants.signals[signal];
});
