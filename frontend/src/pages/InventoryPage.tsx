import { useMutation, useQuery } from '@tanstack/react-query';
import type { ColumnDef } from '@tanstack/react-table';

import { DataTable } from '../components/DataTable';
import { endpoints } from '../api/endpoints';
import { keys } from '../query/keys';
import { queryClient } from '../query/client';
import type { Inventory } from '../types/api';

const columns: ColumnDef<Inventory>[] = [
  { header: 'Product', cell: ({ row }) => row.original.product?.sku ?? 'Unknown' },
  { header: 'Warehouse', cell: ({ row }) => row.original.warehouse?.name ?? 'Unknown' },
  { header: 'On hand', accessorKey: 'onHand' },
  { header: 'Reserved', accessorKey: 'reserved' },
  { header: 'Available', cell: ({ row }) => row.original.onHand - row.original.reserved },
];

export function InventoryPage() {
  const inventory = useQuery({ queryKey: keys.inventory, queryFn: endpoints.inventory });
  const clients = useQuery({ queryKey: keys.clients, queryFn: endpoints.clients });
  const sync = useMutation({
    mutationFn: endpoints.createSyncJob,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.syncJobs }),
  });

  const firstClientId = clients.data?.items[0]?.id;

  return (
    <section>
      <header className="pageHeader">
        <div><p className="eyebrow">Stock control</p><h1>Inventory</h1></div>
        <button disabled={!firstClientId || sync.isPending} onClick={() => firstClientId && sync.mutate({ clientId: firstClientId, type: 'inventory' })}>Queue inventory sync</button>
      </header>
      <DataTable columns={columns} data={inventory.data ?? []} empty="No inventory records yet. Add products and sync inventory." />
    </section>
  );
}
