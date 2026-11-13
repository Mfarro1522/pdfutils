import { describe, expect, it } from 'vitest';
import { hasVisibleDetail, parseError, UserError } from './errors';
import { setLocale } from './i18n/index.svelte';

describe('errors', () => {
  it('review: errors keeps a message the frontend already translated', () => {
    setLocale('es');
    const parsed = parseError(new UserError('Este PDF ya tiene texto.'));
    expect(parsed.message).toBe('Este PDF ya tiene texto.');
    expect(hasVisibleDetail(parsed)).toBe(false);
  });

  it('review: errors maps codes to messages', () => {
    setLocale('es');
    const cases: Array<[string, string, boolean]> = [
      [
        'E:encrypted|pw required',
        'El archivo está protegido con contraseña. Desbloquéalo primero.',
        false,
      ],
      ['E:wrong_password|bad pw', 'La contraseña no es correcta.', false],
      ['E:not_encrypted|plain pdf', 'Este PDF no tiene contraseña.', false],
      ['E:invalid_pdf|bad xref', 'El archivo no es un PDF válido o está dañado.', false],
      [
        'E:not_found|no such file',
        'No se encontró el archivo. Puede que se haya movido o borrado.',
        false,
      ],
      ['E:invalid_selection|page 99', 'Las páginas indicadas no existen en el documento.', false],
      ['E:unsupported_file|.txt', 'Este tipo de archivo no sirve para esta herramienta.', false],
      [
        'E:dependency_missing|gs missing',
        'Falta un programa necesario. Instálalo y vuelve a intentarlo.',
        false,
      ],
      [
        'E:external_failed|exit 1',
        'El programa externo falló. Revisa que el archivo se abra bien.',
        true,
      ],
      ['E:timeout|deadline', 'La operación tardó demasiado y se detuvo.', false],
      ['E:cancelled|aborted', 'Operación cancelada.', false],
      ['E:unknown|unexpected detail', 'Algo salió mal.', true],
    ];

    for (const [wire, expectedMessage, expectDetailVisible] of cases) {
      const parsed = parseError(new Error(wire));
      expect(parsed.message).toBe(expectedMessage);
      expect(hasVisibleDetail(parsed)).toBe(expectDetailVisible);
    }

    expect(parseError(new Error('E:external_failed|gs exited 2')).detail).toBe('gs exited 2');
  });

  it('review: errors treats plain text as unknown', () => {
    setLocale('es');
    const plain = parseError(new Error('disk is full'));
    expect(plain).toEqual({
      code: 'unknown',
      message: 'Algo salió mal.',
      detail: 'disk is full',
    });
    expect(hasVisibleDetail(plain)).toBe(true);

    const unrecognized = parseError('E:brand_new_code|some info');
    expect(unrecognized).toEqual({
      code: 'unknown',
      message: 'Algo salió mal.',
      detail: 'some info',
    });
  });
});
