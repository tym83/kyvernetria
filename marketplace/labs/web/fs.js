// A file system in memory with the part of Node's fs API that Go's js port
// calls. x-inactivation keeps its choice, its crashes and its escapes here,
// as it does in /var/lib/kyvernetria on a node.
const O = { O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536 };

const root = { dir: new Map(), mode: 0o40755, ino: 1 };
const open = new Map();
let nextIno = 2;
let nextFd = 10;
const text = new TextDecoder();

const fail = (code) => Object.assign(new Error(code), { code });
const parts = (path) => path.split("/").filter((p) => p && p !== ".");

function walk(path) {
  let node = root;
  for (const p of parts(path)) {
    if (!node.dir) throw fail("ENOTDIR");
    node = node.dir.get(p);
    if (!node) throw fail("ENOENT");
  }
  return node;
}

function parent(path) {
  const all = parts(path);
  const name = all.pop();
  const node = walk(all.join("/"));
  if (!node.dir) throw fail("ENOTDIR");
  return [node.dir, name];
}

function stat(node) {
  const size = node.data ? node.data.length : 0;
  return {
    dev: 1, ino: node.ino, mode: node.mode, nlink: 1, uid: 0, gid: 0, rdev: 0, size, blksize: 4096, blocks: 1,
    atimeMs: 0, mtimeMs: 0, ctimeMs: 0, isDirectory: () => Boolean(node.dir),
  };
}

function openFile(path, flags, mode) {
  const [dir, name] = name0(path);
  let node = name === undefined ? root : dir.get(name);
  if (node && flags & O.O_CREAT && flags & O.O_EXCL) throw fail("EEXIST");
  if (!node) {
    if (!(flags & O.O_CREAT)) throw fail("ENOENT");
    node = { data: new Uint8Array(0), mode: 0o100000 | mode, ino: nextIno++ };
    dir.set(name, node);
  }
  if (flags & O.O_TRUNC && node.data) node.data = new Uint8Array(0);
  open.set(nextFd, { node, at: 0, append: Boolean(flags & O.O_APPEND) });
  return nextFd++;
}

const name0 = (path) => (parts(path).length ? parent(path) : [root.dir, undefined]);

function handle(fd) {
  const h = open.get(fd);
  if (!h) throw fail("EBADF");
  return h;
}

function readFile(fd, buffer, offset, length, position) {
  const h = handle(fd);
  if (h.node.dir) throw fail("EISDIR");
  const from = position ?? h.at;
  const chunk = h.node.data.subarray(from, from + length);
  buffer.set(chunk, offset);
  if (position === null) h.at += chunk.length;
  return chunk.length;
}

function writeFile(fd, buffer, offset, length, position) {
  const chunk = buffer.subarray(offset, offset + length);
  if (fd === 1 || fd === 2) {
    console.log(text.decode(chunk));
    return length;
  }
  const h = handle(fd);
  const from = position ?? (h.append ? h.node.data.length : h.at);
  const data = new Uint8Array(Math.max(h.node.data.length, from + length));
  data.set(h.node.data);
  data.set(chunk, from);
  h.node.data = data;
  if (position === null) h.at = from + length;
  return length;
}

function unlink(path) {
  const [dir, name] = parent(path);
  const node = dir.get(name);
  if (!node) throw fail("ENOENT");
  if (node.dir) throw fail("EISDIR");
  dir.delete(name);
}

const calls = {
  open: openFile,
  close: (fd) => void open.delete(fd),
  read: readFile,
  write: writeFile,
  fsync: () => undefined,
  fstat: (fd) => stat(handle(fd).node),
  stat: (path) => stat(walk(path)),
  lstat: (path) => stat(walk(path)),
  chmod: (path, mode) => void (walk(path).mode = mode),
  fchmod: (fd, mode) => void (handle(fd).node.mode = 0o100000 | mode),
  readdir: (path) => [...(walk(path).dir ?? new Map()).keys()],
  mkdir(path, mode) {
    const [dir, name] = parent(path);
    if (dir.has(name)) throw fail("EEXIST");
    dir.set(name, { dir: new Map(), mode: 0o40000 | mode, ino: nextIno++ });
  },
  rmdir(path) {
    const [dir, name] = parent(path);
    const node = dir.get(name);
    if (!node) throw fail("ENOENT");
    if (!node.dir) throw fail("ENOTDIR");
    if (node.dir.size) throw fail("ENOTEMPTY");
    dir.delete(name);
  },
  unlink,
  link(from, to) {
    const [dir, name] = parent(to);
    if (dir.has(name)) throw fail("EEXIST");
    dir.set(name, walk(from));
  },
  rename(from, to) {
    const node = walk(from);
    const [dir, name] = parent(to);
    unlink(from);
    dir.set(name, node);
  },
};

export function install() {
  const fs = { constants: O, writeSync: (fd, buffer) => writeFile(fd, buffer, 0, buffer.length, null) };
  for (const [name, call] of Object.entries(calls)) {
    fs[name] = (...args) => {
      const done = args.pop();
      let result;
      try {
        result = call(...args);
      } catch (e) {
        done(e.code ? e : fail("EIO"));
        return;
      }
      done(null, result);
    };
  }
  globalThis.fs = fs;
}
