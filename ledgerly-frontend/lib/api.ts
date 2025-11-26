import { ApiError, CreateExpenseRequest, CreateSettlementRequest } from '@/types';

const API_BASE_URL = process.env.API_BASE_URL || 'http://localhost:8080/v1';

class ApiClient {
  private baseURL: string;

  constructor(baseURL: string) {
    this.baseURL = baseURL;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const url = `${this.baseURL}${endpoint}`;
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...options.headers as Record<string, string>,
    };

    // Add CSRF token for state-changing requests
    if (['POST', 'PUT', 'PATCH', 'DELETE'].includes((options.method || 'GET').toUpperCase())) {
      const csrfToken = this.getCSRFToken();
      if (csrfToken) {
        headers['X-CSRF-Token'] = csrfToken;
      }
    }

    const config: RequestInit = {
      credentials: 'include',
      headers,
      ...options,
    };

    try {
      const response = await fetch(url, config);
      if (!response.ok) {
        const errorData: ApiError = await response.json();
        throw new Error(errorData.message || 'API request failed');
      }
      return await response.json();
    } catch (error) {
      if (error instanceof Error) {
        throw error;
      }
      throw new Error('Network error');
    }
  }

  private getCSRFToken(): string | null {
    // Read CSRF token from cookie
    const cookies = document.cookie.split(';');
    for (const cookie of cookies) {
      const [name, value] = cookie.trim().split('=');
      if (name === 'csrf_token') {
        return decodeURIComponent(value);
      }
    }
    return null;
  }

  async get<T>(endpoint: string): Promise<T> {
    return this.request<T>(endpoint, { method: 'GET' });
  }

  async post<T>(endpoint: string, data?: any): Promise<T> {
    return this.request<T>(endpoint, {
      method: 'POST',
      body: data ? JSON.stringify(data) : undefined,
    });
  }

  async put<T>(endpoint: string, data?: any): Promise<T> {
    return this.request<T>(endpoint, {
      method: 'PUT',
      body: data ? JSON.stringify(data) : undefined,
    });
  }

  async delete<T>(endpoint: string): Promise<T> {
    return this.request<T>(endpoint, { method: 'DELETE' });
  }

  async upload(endpoint: string, formData: FormData): Promise<any> {
    const url = `${this.baseURL}${endpoint}`;
    const response = await fetch(url, {
      method: 'POST',
      credentials: 'include',
      body: formData,
    });
    if (!response.ok) {
      const errorData: ApiError = await response.json();
      throw new Error(errorData.message || 'Upload failed');
    }
    return await response.json();
  }
}

export const api = new ApiClient(API_BASE_URL);

// Auth endpoints
export const authApi = {
  login: (data: { email: string; password: string }) => api.post('/auth/login', data),
  register: (data: { email: string; password: string; name: string }) => api.post('/auth/register', data),
  logout: () => api.post('/auth/logout'),
  refresh: () => api.post('/auth/refresh'),
  me: () => api.get('/auth/me'),
  forgotPassword: (data: { email: string }) => api.post('/auth/forgot', data),
  resetPassword: (data: { token: string; password: string }) => api.post('/auth/reset', data),
};

// Groups
export const groupsApi = {
  list: () => api.get('/groups'),
  get: (id: string) => api.get(`/groups/${id}`),
  create: (data: any) => api.post('/groups', data),
  update: (id: string, data: any) => api.put(`/groups/${id}`, data),
  delete: (id: string) => api.delete(`/groups/${id}`),
  addMember: (id: string, email: string) => api.post(`/groups/${id}/members`, { email }),
  removeMember: (id: string, userId: string) => api.delete(`/groups/${id}/members/${userId}`),
};

// Expenses
export const expensesApi = {
  list: (groupId: string, params?: { cursor?: string; limit?: number }) => {
    const query = params ? `?${new URLSearchParams(params as any)}` : '';
    return api.get(`/groups/${groupId}/expenses${query}`);
  },
  get: (id: string) => api.get(`/expenses/${id}`),
  create: (data: CreateExpenseRequest) => api.post('/expenses', data),
  update: (id: string, data: CreateExpenseRequest) => api.put(`/expenses/${id}`, data),
  delete: (id: string) => api.delete(`/expenses/${id}`),
};

// Balances
export const balancesApi = {
  get: (groupId: string) => api.get(`/groups/${groupId}/balances`),
};

// Settlements
export const settlementsApi = {
  list: (groupId: string) => api.get(`/groups/${groupId}/settlements`),
  create: (groupId: string, data: CreateSettlementRequest) => api.post(`/groups/${groupId}/settlements`, data),
  suggest: (groupId: string) => api.get(`/groups/${groupId}/settlements/suggest`),
};

// Invites
export const invitesApi = {
  list: () => api.get('/invites'),
  accept: (token: string) => api.post('/invites/accept', { token }),
  decline: (id: string) => api.delete(`/invites/${id}`),
};

// FX Rates
export const fxApi = {
  getRates: (base: string) => api.get(`/fx/rates?base=${base}`),
};