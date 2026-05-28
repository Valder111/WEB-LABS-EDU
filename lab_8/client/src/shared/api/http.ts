/** Ошибка API (используется axios-интерцептором и UI). */
export class ApiError extends Error {
  code?: string
  field?: string
  status?: number

  constructor(message: string, opts?: { code?: string; field?: string; status?: number }) {
    super(message)
    this.name = 'ApiError'
    this.code = opts?.code
    this.field = opts?.field
    this.status = opts?.status
  }
}
