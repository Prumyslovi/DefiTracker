// Форматирует дату по местному календарю браузера без преобразования в UTC.
export function toLocalDate(value: Date): string {
  const year = value.getFullYear()
  const month = String(value.getMonth() + 1).padStart(2, '0')
  const day = String(value.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

// Вычисляет начало периода в календарных днях пользователя.
export function dateDaysAgo(endDate: string, days: number): string {
  const [year, month, day] = endDate.split('-').map(Number)
  const date = new Date(year, month - 1, day)
  date.setDate(date.getDate() - days + 1)
  return toLocalDate(date)
}
