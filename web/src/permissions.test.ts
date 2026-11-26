import { describe, expect, it } from 'vitest';
import { hasPermission } from './permissions';

describe('menu and route authorization', () => {
  it('allows the server wildcard and exact permissions only', () => {
    expect(hasPermission(['*'], 'users.read')).toBe(true);
    expect(hasPermission(['users.read'], 'users.read')).toBe(true);
    expect(hasPermission(['files.read', 'rbac.context'], 'users.read')).toBe(false);
    expect(hasPermission(['users.write'], 'users.read')).toBe(false);
    expect(hasPermission(['users.*'], 'users.read')).toBe(false);
    expect(hasPermission([], 'users.read')).toBe(false);
  });
});
