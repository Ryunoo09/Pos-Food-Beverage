import type { ReactNode } from 'react'
import { cn } from '../../utils/cn'
import { Skeleton } from './Skeleton'

export interface Column<T> {
  key: string
  header: ReactNode
  render: (row: T) => ReactNode
  className?: string
}

export interface DataTableProps<T> {
  columns: Column<T>[]
  rows: T[]
  rowKey: (row: T) => string
  loading?: boolean
  error?: string
  onRetry?: () => void
  empty?: string
}

export function DataTable<T>({
  columns,
  rows,
  rowKey,
  loading = false,
  error,
  onRetry,
  empty = 'Belum ada data.',
}: DataTableProps<T>) {
  return (
    // @container: di layar sempit baris menumpuk jadi kartu berlabel, bukan
    // tabel yang digeser horizontal. Di lebar normal tampilan tetap tabel.
    <div className="@container">
      <div className="overflow-x-auto">
        <table className="w-full min-w-max text-left text-sm @max-3xl:block @max-3xl:min-w-0">
          <thead className="text-xs text-muted @max-3xl:hidden">
            <tr>
              {columns.map((column) => (
                <th
                  key={column.key}
                  scope="col"
                  className={cn('px-4 py-2.5 font-normal whitespace-nowrap', column.className)}
                >
                  {column.header}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y divide-rule @max-3xl:block">
            {loading &&
              Array.from({ length: 5 }, (_, index) => (
                <tr key={`skeleton-${index}`} className="@max-3xl:block @max-3xl:py-2">
                  {columns.map((column) => (
                    <td
                      key={column.key}
                      className="px-4 py-3 @max-3xl:flex @max-3xl:gap-3 @max-3xl:px-3 @max-3xl:py-1"
                    >
                      <span className="hidden @max-3xl:block @max-3xl:w-28 @max-3xl:shrink-0" />
                      <Skeleton className="h-4 w-full" />
                    </td>
                  ))}
                </tr>
              ))}

            {!loading && error && (
              <tr className="@max-3xl:block">
                <td colSpan={columns.length} className="px-4 py-8 text-center">
                  <p className="text-sm text-negative">{error}</p>
                  {onRetry && (
                    <button
                      type="button"
                      onClick={onRetry}
                      className="mt-2 min-h-11 text-sm font-medium text-ink underline underline-offset-4"
                    >
                      Coba lagi
                    </button>
                  )}
                </td>
              </tr>
            )}

            {!loading && !error && rows.length === 0 && (
              <tr className="@max-3xl:block">
                <td
                  colSpan={columns.length}
                  className="px-4 py-8 text-center text-sm text-muted"
                >
                  {empty}
                </td>
              </tr>
            )}

            {!loading &&
              !error &&
              rows.map((row) => (
                <tr
                  key={rowKey(row)}
                  className="hover:bg-raised @max-3xl:block @max-3xl:py-2"
                >
                  {columns.map((column) => (
                    <td
                      key={column.key}
                      className={cn(
                        'px-4 py-3 @max-3xl:flex @max-3xl:gap-3 @max-3xl:px-3 @max-3xl:py-1',
                        column.className,
                      )}
                    >
                      {column.header !== '' && (
                        <span className="hidden @max-3xl:block @max-3xl:w-28 @max-3xl:shrink-0 @max-3xl:text-xs @max-3xl:text-muted">
                          {column.header}
                        </span>
                      )}
                      {column.render(row)}
                    </td>
                  ))}
                </tr>
              ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
