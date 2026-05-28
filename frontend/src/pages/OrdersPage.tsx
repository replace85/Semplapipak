import { useMutation, useQuery } from '@tanstack/react-query';
import type { ColumnDef } from '@tanstack/react-table';

import { DataTable } from '../components/DataTable';
import { endpoints } from '../api/endpoints';
import { keys } from '../query/keys';
import { queryClient } from '../query/client';
import type { Order, SyncJob } from '../types/api';

const orderColumns: ColumnDef<Order>[] = [
  { header: 'External order', accessorKey: 'externalId' },
  { header: 'Status', accessorKey: 'status' },
  { header: 'Total', cell: ({ row }) => `$${(row.original.totalCents / 100).toFixed(2)}` },
  { header: 'Ordered', cell: ({ row }) => new Date(row.original.orderedAt).toLocaleString() },
];

const jobColumns: ColumnDef<SyncJob>[] = [
  { header: 'Type', accessorKey: 'type' },
  { header: 'Status', accessorKey: 'status' },
  { header: 'Message', accessorKey: 'message' },
];

export function OrdersPage() {
  const orders = useQuery({ queryKey: keys.orders, queryFn: endpoints.orders });
  const jobs = useQuery({ queryKey: keys.syncJobs, queryFn: endpoints.syncJobs });
  const clients = useQuery({ queryKey: keys.clients, queryFn: endpoints.clients });
  const sync = useMutation({
    mutationFn: endpoints.createSyncJob,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.syncJobs }),
  });
  const firstClientId = clients.data?.items[0]?.id;

  return (
    <section>
      <header className="pageHeader">
        <div><p className="eyebrow">Marketplace operations</p><h1>Orders and sync jobs</h1></div>
        <button disabled={!firstClientId || sync.isPending} onClick={() => firstClientId && sync.mutate({ clientId: firstClientId, type: 'orders' })}>Queue order sync</button>
      </header>
      <div className="stack">
        <DataTable columns={orderColumns} data={orders.data?.items ?? []} empty="No orders synced yet." />
        <DataTable columns={jobColumns} data={jobs.data ?? []} empty="No sync jobs queued yet." />
      </div>
    </section>
  );
}
