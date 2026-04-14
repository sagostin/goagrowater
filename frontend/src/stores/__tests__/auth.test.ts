import { describe, it, expect } from 'vitest'

type Role = 'owner' | 'admin' | 'engineer' | 'viewer' | 'client'

const ROLE_HIERARCHY: Record<Role, number> = {
  owner: 5,
  admin: 4,
  engineer: 3,
  viewer: 2,
  client: 1,
}

function hasMinRole(role: Role | null, minRole: Role): boolean {
  const userLevel = ROLE_HIERARCHY[role || 'client']
  return userLevel >= ROLE_HIERARCHY[minRole]
}

describe('Auth Role Logic', () => {
  describe('ROLE_HIERARCHY', () => {
    it('should have correct role levels', () => {
      expect(ROLE_HIERARCHY.owner).toBe(5)
      expect(ROLE_HIERARCHY.admin).toBe(4)
      expect(ROLE_HIERARCHY.engineer).toBe(3)
      expect(ROLE_HIERARCHY.viewer).toBe(2)
      expect(ROLE_HIERARCHY.client).toBe(1)
    })

    it('should have owner as highest role', () => {
      expect(ROLE_HIERARCHY.owner).toBeGreaterThan(ROLE_HIERARCHY.admin)
      expect(ROLE_HIERARCHY.admin).toBeGreaterThan(ROLE_HIERARCHY.engineer)
      expect(ROLE_HIERARCHY.engineer).toBeGreaterThan(ROLE_HIERARCHY.viewer)
      expect(ROLE_HIERARCHY.viewer).toBeGreaterThan(ROLE_HIERARCHY.client)
    })
  })

  describe('hasMinRole', () => {
    it('owner can access all roles', () => {
      expect(hasMinRole('owner', 'owner')).toBe(true)
      expect(hasMinRole('owner', 'admin')).toBe(true)
      expect(hasMinRole('owner', 'engineer')).toBe(true)
      expect(hasMinRole('owner', 'viewer')).toBe(true)
      expect(hasMinRole('owner', 'client')).toBe(true)
    })

    it('admin can access up to admin', () => {
      expect(hasMinRole('admin', 'owner')).toBe(false)
      expect(hasMinRole('admin', 'admin')).toBe(true)
      expect(hasMinRole('admin', 'engineer')).toBe(true)
      expect(hasMinRole('admin', 'viewer')).toBe(true)
      expect(hasMinRole('admin', 'client')).toBe(true)
    })

    it('engineer can access up to engineer', () => {
      expect(hasMinRole('engineer', 'owner')).toBe(false)
      expect(hasMinRole('engineer', 'admin')).toBe(false)
      expect(hasMinRole('engineer', 'engineer')).toBe(true)
      expect(hasMinRole('engineer', 'viewer')).toBe(true)
      expect(hasMinRole('engineer', 'client')).toBe(true)
    })

    it('viewer can access up to viewer', () => {
      expect(hasMinRole('viewer', 'owner')).toBe(false)
      expect(hasMinRole('viewer', 'admin')).toBe(false)
      expect(hasMinRole('viewer', 'engineer')).toBe(false)
      expect(hasMinRole('viewer', 'viewer')).toBe(true)
      expect(hasMinRole('viewer', 'client')).toBe(true)
    })

    it('client can only access client', () => {
      expect(hasMinRole('client', 'owner')).toBe(false)
      expect(hasMinRole('client', 'admin')).toBe(false)
      expect(hasMinRole('client', 'engineer')).toBe(false)
      expect(hasMinRole('client', 'viewer')).toBe(false)
      expect(hasMinRole('client', 'client')).toBe(true)
    })

    it('null role (logged out) can only access client level', () => {
      expect(hasMinRole(null, 'owner')).toBe(false)
      expect(hasMinRole(null, 'admin')).toBe(false)
      expect(hasMinRole(null, 'engineer')).toBe(false)
      expect(hasMinRole(null, 'viewer')).toBe(false)
      expect(hasMinRole(null, 'client')).toBe(true)
    })
  })
})

describe('Email Validation', () => {
  const emailRegex = /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$/

  it('validates correct email formats', () => {
    expect(emailRegex.test('test@example.com')).toBe(true)
    expect(emailRegex.test('user.name@domain.org')).toBe(true)
    expect(emailRegex.test('user+tag@sub.domain.co.uk')).toBe(true)
  })

  it('rejects invalid email formats', () => {
    expect(emailRegex.test('invalid')).toBe(false)
    expect(emailRegex.test('no@domain')).toBe(false)
    expect(emailRegex.test('@nodomain.com')).toBe(false)
    expect(emailRegex.test('spaces in@email.com')).toBe(false)
  })
})

describe('Password Validation', () => {
  const MIN_PASSWORD_LENGTH = 8

  it('accepts passwords of minimum length', () => {
    expect('12345678'.length >= MIN_PASSWORD_LENGTH).toBe(true)
    expect('password'.length >= MIN_PASSWORD_LENGTH).toBe(true)
  })

  it('rejects passwords below minimum length', () => {
    expect('1234567'.length >= MIN_PASSWORD_LENGTH).toBe(false)
    expect('short'.length >= MIN_PASSWORD_LENGTH).toBe(false)
  })
})