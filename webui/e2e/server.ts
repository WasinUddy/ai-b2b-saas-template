import { spawn, type ChildProcess } from 'node:child_process'
import { createWriteStream } from 'node:fs'
import { access, constants, mkdir, mkdtemp, open, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const readyTimeoutMs = 20_000
const shutdownGraceMs = 12_000
const sqliteMagic = 'SQLite format 3'

export interface RunningApi {
  baseURL: string
  stop: () => Promise<void>
}

interface LogFollow {
  path: string
  text: () => string
  write: (chunk: string) => void
  fail: (error: Error) => void
  spawnError: () => Error | undefined
  close: () => void
}

export async function startApi(workerIndex: number): Promise<RunningApi> {
  const root = repositoryRoot()
  const bin = join(root, '.cache/e2e/api')
  const webDir = join(root, 'webui/dist')
  await assertPresent(bin, 'compiled API')
  await assertPresent(join(webDir, 'index.html'), 'built frontend')

  const dbDir = await mkdtemp(join(tmpdir(), 'saas-e2e-'))
  const dbFile = join(dbDir, 'app.db')
  const logDir = join(root, '.cache/e2e')
  await mkdir(logDir, { recursive: true })
  const logs = followLogs(join(logDir, `api-${workerIndex}.log`))
  const requestLogFile = join(logDir, `requests-${workerIndex}.jsonl`)
  const child = spawnApi(bin, root, webDir, dbFile, requestLogFile, logs)
  try {
    await waitForGroup(child, logs, /msg="?(database migrated)"?[^\n]*\n/)
    const addr = await waitForGroup(child, logs, /msg=listening addr="?([^"\s]+)"?[^\n]*\n/)
    const baseURL = `http://${addr}`
    await waitForHealth(baseURL)
    await assertSQLiteHeader(dbFile)
    return runningApi(child, logs, dbDir, baseURL)
  } catch (error) {
    await stopProcess(child)
    logs.close()
    await rm(dbDir, { recursive: true, force: true })
    const message = error instanceof Error ? error.message : String(error)
    throw new Error(`${message}\nserver log: ${logs.path}`, { cause: error })
  }
}

function repositoryRoot(): string {
  return resolve(dirname(fileURLToPath(import.meta.url)), '../..')
}

function sqliteDSN(dbFile: string): string {
  const pragmas = [
    '_pragma=foreign_keys(1)',
    '_pragma=busy_timeout(5000)',
    '_pragma=journal_mode(WAL)',
  ].join('&')
  return `file:${dbFile}?${pragmas}`
}

async function assertPresent(path: string, label: string): Promise<void> {
  try {
    await access(path, constants.R_OK)
  } catch {
    throw new Error(`${label} not found at ${path}. Run make test-e2e.`)
  }
}

function followLogs(path: string): LogFollow {
  const stream = createWriteStream(path, { flags: 'w' })
  stream.on('error', () => undefined)
  let text = ''
  let startupError: Error | undefined
  return {
    path,
    text: () => text,
    write: (chunk) => {
      text += chunk
      if (text.length > 32_000) {
        text = text.slice(-32_000)
      }
      stream.write(chunk)
    },
    fail: (error) => {
      startupError = error
    },
    spawnError: () => startupError,
    close: () => {
      stream.end()
    },
  }
}

function spawnApi(
  bin: string,
  root: string,
  webDir: string,
  dbFile: string,
  requestLogFile: string,
  logs: LogFollow,
): ChildProcess {
  const child = spawn(bin, {
    cwd: root,
    env: {
      ...process.env,
      HTTP_ADDR: '127.0.0.1:0',
      DB_DSN: sqliteDSN(dbFile),
      DB_AUTO_MIGRATE: 'true',
      WEBUI_DIR: webDir,
      AUTH_ENABLED: 'false',
      REQUEST_LOG_FILE: requestLogFile,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  })
  child.on('error', logs.fail)
  child.stdout?.setEncoding('utf8')
  child.stderr?.setEncoding('utf8')
  child.stdout?.on('data', (chunk: string | Buffer) => {
    logs.write(String(chunk))
  })
  child.stderr?.on('data', (chunk: string | Buffer) => {
    logs.write(String(chunk))
  })
  return child
}

async function waitForGroup(
  child: ChildProcess,
  logs: LogFollow,
  pattern: RegExp,
): Promise<string> {
  const deadline = Date.now() + readyTimeoutMs
  while (Date.now() <= deadline) {
    throwIfStopped(child, logs, pattern)
    const value = logs.text().match(pattern)?.[1]
    if (value) {
      return value
    }
    await delay(20)
  }
  throw new Error(`timed out waiting for ${pattern}\n${logs.text()}`)
}

function throwIfStopped(child: ChildProcess, logs: LogFollow, pattern: RegExp): void {
  const startup = logs.spawnError()
  if (startup) {
    throw new Error(`failed to start API: ${startup.message}\n${logs.text()}`)
  }
  if (child.exitCode === null && child.signalCode === null) {
    return
  }
  const code = child.exitCode ?? child.signalCode
  throw new Error(`API exited (${code}) before ${pattern}\n${logs.text()}`)
}

async function waitForHealth(baseURL: string): Promise<void> {
  const deadline = Date.now() + readyTimeoutMs
  let last = 'no response'
  while (Date.now() <= deadline) {
    try {
      const response = await fetch(`${baseURL}/healthz`, { signal: AbortSignal.timeout(1_000) })
      if (response.ok) {
        await response.body?.cancel()
        return
      }
      last = `HTTP ${response.status}`
      await response.body?.cancel()
    } catch (error) {
      last = error instanceof Error ? error.message : String(error)
    }
    await delay(50)
  }
  throw new Error(`GET /healthz did not succeed: ${last}`)
}

async function assertSQLiteHeader(dbFile: string): Promise<void> {
  const handle = await open(dbFile, 'r')
  try {
    const header = Buffer.alloc(16)
    const { bytesRead } = await handle.read(header, 0, 16, 0)
    const magic = header.toString('utf8', 0, sqliteMagic.length)
    if (bytesRead < sqliteMagic.length || magic !== sqliteMagic) {
      throw new Error(`expected a migrated SQLite database at ${dbFile}`)
    }
  } finally {
    await handle.close()
  }
}

function runningApi(
  child: ChildProcess,
  logs: LogFollow,
  dbDir: string,
  baseURL: string,
): RunningApi {
  return {
    baseURL,
    stop: async () => {
      await stopProcess(child)
      logs.close()
      await rm(dbDir, { recursive: true, force: true })
    },
  }
}

function whenExited(child: ChildProcess): Promise<void> {
  return new Promise((resolve) => {
    child.once('exit', () => {
      resolve()
    })
    if (child.exitCode !== null || child.signalCode !== null) {
      resolve()
    }
  })
}

async function stopProcess(child: ChildProcess): Promise<void> {
  const exited = whenExited(child)
  if (child.exitCode === null && child.signalCode === null) {
    child.kill('SIGTERM')
  }
  let timer: ReturnType<typeof setTimeout> | undefined
  const timeout = new Promise<'timeout'>((resolve) => {
    timer = setTimeout(() => {
      resolve('timeout')
    }, shutdownGraceMs)
  })
  const result = await Promise.race([exited.then(() => 'exited' as const), timeout])
  if (timer) {
    clearTimeout(timer)
  }
  if (result === 'timeout') {
    child.kill('SIGKILL')
    await exited
  }
}

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => {
    setTimeout(resolve, ms)
  })
}
