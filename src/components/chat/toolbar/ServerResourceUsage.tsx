import { Server } from '@/components/icons/reicon'
import { DropdownMenuSeparator } from '@/components/ui/dropdown-menu'
import { formatBytes } from '@/lib/format-bytes'
import { useSystemResources } from '@/services/system-resources'
import { DetailsRow, DetailsRows } from './DetailsRow'

function formatUsage(used: number, total: number): string {
  const percent = total ? Math.round((used / total) * 100) : 0
  return `${formatBytes(used)} / ${formatBytes(total)} (${percent}%)`
}

/**
 * Details menu section: CPU, memory, and disks of the server that runs the session.
 * Render it only inside the open menu, because it polls while mounted.
 */
export function ServerResourceUsage({ serverId }: { serverId?: string }) {
  const { data, isError } = useSystemResources(serverId)
  if (isError) return null

  return (
    <>
      <DetailsRows testId="thread-details-resources">
        <DetailsRow
          Icon={Server}
          label="CPU"
          value={data ? `${Math.round(data.cpuPercent)}%` : '–'}
        />
        <DetailsRow
          label="Memory"
          value={data ? formatUsage(data.memoryUsed, data.memoryTotal) : '–'}
        />
        {!data && <DetailsRow label="Disk /" value="–" />}
        {data?.disks?.map(disk => (
          <DetailsRow
            key={disk.path}
            label={`Disk ${disk.path}`}
            value={formatUsage(disk.used, disk.total)}
          />
        ))}
      </DetailsRows>
      <DropdownMenuSeparator />
    </>
  )
}
