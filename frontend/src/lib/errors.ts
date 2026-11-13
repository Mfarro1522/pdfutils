import { t } from './i18n/index.svelte';

export type ErrorCode =
  | 'encrypted'
  | 'wrong_password'
  | 'not_encrypted'
  | 'invalid_pdf'
  | 'not_found'
  | 'invalid_selection'
  | 'unsupported_file'
  | 'dependency_missing'
  | 'external_failed'
  | 'timeout'
  | 'cancelled'
  | 'unknown';

export interface ParsedError {
  code: ErrorCode;
  message: string;
  detail?: string;
}

const KNOWN_CODES: ReadonlySet<string> = new Set<ErrorCode>([
  'encrypted',
  'wrong_password',
  'not_encrypted',
  'invalid_pdf',
  'not_found',
  'invalid_selection',
  'unsupported_file',
  'dependency_missing',
  'external_failed',
  'timeout',
  'cancelled',
  'unknown',
]);

/**
 * An error whose message is already translated for the user, raised by
 * the frontend itself. It is shown as is instead of as an unknown failure.
 */
export class UserError extends Error {}

const PREFIX_RE = /^E:([a-z0-9_]+)\|(.*)$/s;

/**
 * Parses a backend (`E:<code>|<detail>`) or raw frontend error into a
 * localized message paired with optional technical detail.
 */
export function parseError(err: unknown): ParsedError {
  if (err instanceof UserError) return { code: 'unknown', message: err.message };
  const raw = err instanceof Error ? err.message : String(err ?? '');
  const trimmed = raw.trim();
  if (!trimmed) {
    return { code: 'unknown', message: t('errors.unknown') };
  }

  const match = PREFIX_RE.exec(trimmed);
  if (!match) {
    return {
      code: 'unknown',
      message: t('errors.unknown'),
      detail: trimmed,
    };
  }

  const [, rawCode, rawDetail] = match;
  const code: ErrorCode = KNOWN_CODES.has(rawCode) ? (rawCode as ErrorCode) : 'unknown';
  const detail = rawDetail.trim() || undefined;
  return {
    code,
    message: t(`errors.${code}`),
    ...(detail ? { detail } : {}),
  };
}

/** True when the error should surface its raw English detail below the localized message. */
export function hasVisibleDetail(err: ParsedError): boolean {
  return (err.code === 'unknown' || err.code === 'external_failed') && Boolean(err.detail);
}

/** Creates an Error formatted with the wire prefix expected by `parseError`. */
export function codedError(code: ErrorCode, detail = ''): Error {
  return new Error(`E:${code}|${detail}`);
}
