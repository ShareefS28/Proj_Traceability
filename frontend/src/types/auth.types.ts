export interface Permission {
  id: number
  module: string
  action: string
  description: string
}

export interface Role {
  id: number
  name: string
  description: string
  permissions: Permission[]
}

export interface User {
  id: number
  email: string
  name: string
  role_id: number
  role: Role
  created_at: string
  updated_at: string
}

export interface ApiResponse<T> {
  data: T
}

export interface ApiError {
  error: {
    code: string
    message: string
  }
}

export interface LoginResponse {
  data: {
    user: User
  }
}

// JWT payload decoded on frontend
export interface JWTPayload {
  user_id: number
  email: string
  name: string
  role: string
  permissions: string[]
  jti: string
  exp: number
}
