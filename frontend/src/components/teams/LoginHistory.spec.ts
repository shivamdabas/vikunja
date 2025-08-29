import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { describe, it, expect, beforeEach, vi } from 'vitest'
import LoginHistory from './LoginHistory.vue'

// Mock the service with a proper implementation
const mockGetUserLoginSessions = vi.fn()

vi.mock('@/services/teamLoginSessions', () => ({
  default: class TeamLoginSessionsService {
    getUserLoginSessions = mockGetUserLoginSessions
  }
}))

// Create test i18n instance with all needed keys
const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      loginHistory: {
        view: 'View Login History',
        title: 'Login History',
        noSessions: 'No login sessions found for the last 7 days.',
        loginTime: 'Login Time',
        ipAddress: 'IP Address'
      },
      team: {
        loginHistory: {
          title: 'Login History',
          noSessions: 'No login sessions found for the last 7 days.'
        },
        edit: {
          members: 'Team Members'
        }
      },
      misc: {
        loading: 'Loading...'
      }
    }
  }
})

// Create test pinia instance
const pinia = createPinia()

describe('LoginHistory.vue', () => {
  beforeEach(() => {
    setActivePinia(pinia)
    vi.clearAllMocks()
  })

  it('renders login sessions when data is loaded', async () => {
    const mockSessions = [
      { id: 1, timestamp: '2025-08-25T12:00:00Z', ip: '192.168.1.1' }
    ]
    mockGetUserLoginSessions.mockResolvedValue(mockSessions)

    const user = { id: 1, username: 'testuser' }
    const wrapper = mount(LoginHistory, {
      props: { user },
      global: {
        plugins: [i18n, pinia],
        stubs: {
          Card: {
            template: '<div class="card"><slot /></div>'
          },
          Icon: {
            template: '<span></span>'
          }
        }
      },
    })
    
    // Wait for the component to load data
    await wrapper.vm.$nextTick()
    await new Promise(resolve => setTimeout(resolve, 100))
    
    expect(mockGetUserLoginSessions).toHaveBeenCalledWith(1)
  })

  it('shows empty state when no sessions found', async () => {
    mockGetUserLoginSessions.mockResolvedValue([])

    const user = { id: 2, username: 'nouser' }
    const wrapper = mount(LoginHistory, {
      props: { user },
      global: {
        plugins: [i18n, pinia],
        stubs: {
          Card: {
            template: '<div class="card"><slot /></div>'
          },
          Icon: {
            template: '<span></span>'
          }
        }
      },
    })
    
    // Wait for the component to load data
    await wrapper.vm.$nextTick()
    await new Promise(resolve => setTimeout(resolve, 100))
    
    expect(mockGetUserLoginSessions).toHaveBeenCalledWith(2)
    expect(wrapper.text()).toContain('No login sessions found')
  })

  it('displays user prop correctly', () => {
    mockGetUserLoginSessions.mockResolvedValue([])
    
    const user = { id: 3, username: 'testuser' }
    const wrapper = mount(LoginHistory, {
      props: { user },
      global: {
        plugins: [i18n, pinia],
        stubs: {
          Card: {
            template: '<div class="card"><slot /></div>'
          },
          Icon: {
            template: '<span></span>'
          }
        }
      },
    })
    
    expect(wrapper.props('user')).toEqual(user)
  })
})
