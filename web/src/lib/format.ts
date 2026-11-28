/** Number in Finnish format with a fixed number of decimals: "4,7" */
export function formatNumber(value: number, decimals = 0): string {
  return value.toLocaleString('fi-FI', {
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  })
}
