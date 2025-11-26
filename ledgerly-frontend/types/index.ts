export interface User {
  id: string;
  email: string;
  name: string;
  avatar_url?: string;
  locale: string;
  default_currency: string;
  created_at: string;
  updated_at: string;
}

export interface Group {
  id: string;
  name: string;
  currency: string;
  created_by: string;
  created_at: string;
  updated_at: string;
  archived_at?: string;
}

export interface GroupMember {
  id: string;
  group_id: string;
  user_id: string;
  role: 'admin' | 'member';
  status: 'active' | 'pending';
  user: User;
}

export interface Expense {
  id: string;
  group_id: string;
  created_by: string;
  description: string;
  category: string;
  currency: string;
  amount_minor: number;
  exchange_rate: number; // scaled by 1e6
  date: string;
  notes?: string;
  has_attachment: boolean;
  attachment_key?: string;
  is_recurring: boolean;
  recurrence_rule?: string;
  created_at: string;
  updated_at: string;
  version: number;
  user: User;
  splits: ExpenseSplit[];
}

export interface ExpenseSplit {
  id: string;
  expense_id: string;
  user_id: string;
  share_minor: number;
  method: 'equal' | 'percent' | 'shares' | 'itemized';
  item_ref?: string;
  user: User;
}

export interface Settlement {
  id: string;
  group_id: string;
  payer_id: string;
  payee_id: string;
  currency: string;
  amount_minor: number;
  method: 'cash' | 'app_link';
  external_ref?: string;
  created_at: string;
  payer: User;
  payee: User;
}

export interface Balance {
  user_id: string;
  amount_minor: number;
  currency: string;
}

export interface ActivityLog {
  id: string;
  group_id?: string;
  user_id?: string;
  type: string;
  payload: any;
  created_at: string;
}

export interface Invite {
  id: string;
  group_id: string;
  email: string;
  token: string;
  status: 'pending' | 'accepted' | 'declined';
  created_at: string;
}

export interface Attachment {
  key: string;
  filename: string;
  mime_type: string;
  size: number;
  url: string;
  thumbnail_url?: string;
}

export interface ApiError {
  error_code: string;
  message: string;
  details?: any;
}

export interface PaginatedResponse<T> {
  data: T[];
  cursor?: string;
  has_more: boolean;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface SignupRequest {
  email: string;
  password: string;
  name: string;
}

export interface RefreshRequest {
  refresh_token: string;
}

export interface CreateGroupRequest {
  name: string;
  currency: string;
  member_emails: string[];
}

export interface CreateExpenseRequest {
  group_id: string;
  description: string;
  category: string;
  currency: string;
  amount_minor: number;
  exchange_rate: number;
  date: string;
  notes?: string;
  splits: ExpenseSplitRequest[];
  attachment_key?: string;
  is_recurring: boolean;
  recurrence_rule?: string;
  idempotency_key: string;
}

export interface ExpenseSplitRequest {
  user_id: string;
  share_minor: number;
  method: 'equal' | 'percent' | 'shares' | 'itemized';
  item_ref?: string;
}

export interface CreateSettlementRequest {
  group_id: string;
  payer_id: string;
  payee_id: string;
  currency: string;
  amount_minor: number;
  method: 'cash' | 'app_link';
  external_ref?: string;
}

export interface InviteRequest {
  group_id: string;
  email: string;
}

export interface UploadUrlRequest {
  filename: string;
  mime_type: string;
  size: number;
}

export interface UploadUrlResponse {
  url: string;
  key: string;
}

export interface AnalyticsRequest {
  group_id: string;
  start_date: string;
  end_date: string;
}

export interface AnalyticsResponse {
  total_expenses: number;
  total_settlements: number;
  balances: Balance[];
  category_breakdown: { [category: string]: number };
}

export interface SimulationRequest {
  group_id: string;
  settlements: CreateSettlementRequest[];
}

export interface SimulationResponse {
  balances: Balance[];
  remaining_debt: number;
}