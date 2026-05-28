import { useMutation, useQuery } from '@tanstack/react-query';
import { useForm } from '@tanstack/react-form';
import type { ColumnDef } from '@tanstack/react-table';

import { DataTable } from '../components/DataTable';
import { endpoints } from '../api/endpoints';
import { keys } from '../query/keys';
import { queryClient } from '../query/client';
import type { Product } from '../types/api';
import { productSchema } from '../forms/schemas';

const columns: ColumnDef<Product>[] = [
  { header: 'SKU', accessorKey: 'sku' },
  { header: 'Name', accessorKey: 'name' },
  { header: 'Status', accessorKey: 'status' },
  { header: 'Price', cell: ({ row }) => `$${(row.original.priceCents / 100).toFixed(2)}` },
];

export function ProductsPage() {
  const products = useQuery({ queryKey: keys.products, queryFn: endpoints.products });
  const clients = useQuery({ queryKey: keys.clients, queryFn: endpoints.clients });
  const createProduct = useMutation({
    mutationFn: endpoints.createProduct,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.products }),
  });
  const form = useForm({
    defaultValues: { clientId: '', sku: '', name: '', status: 'active', priceCents: 0 },
    onSubmit: async ({ value }) => {
      const parsed = productSchema.safeParse({ ...value, priceCents: Number(value.priceCents) });
      if (parsed.success) await createProduct.mutateAsync(parsed.data);
    },
  });

  return (
    <section>
      <header className="pageHeader"><div><p className="eyebrow">Catalog</p><h1>Products</h1></div></header>
      <div className="split">
        <form className="form" onSubmit={(event) => { event.preventDefault(); form.handleSubmit(); }}>
          <h2>Add product</h2>
          <form.Field name="clientId">{(field) => <label>Client<select value={field.state.value} onChange={(event) => field.handleChange(event.target.value)}><option value="">Select client</option>{clients.data?.items.map((client) => <option key={client.id} value={client.id}>{client.name}</option>)}</select></label>}</form.Field>
          <form.Field name="sku">{(field) => <label>SKU<input value={field.state.value} onChange={(event) => field.handleChange(event.target.value)} /></label>}</form.Field>
          <form.Field name="name">{(field) => <label>Name<input value={field.state.value} onChange={(event) => field.handleChange(event.target.value)} /></label>}</form.Field>
          <form.Field name="priceCents">{(field) => <label>Price cents<input type="number" value={field.state.value} onChange={(event) => field.handleChange(Number(event.target.value))} /></label>}</form.Field>
          <button disabled={createProduct.isPending}>Create product</button>
        </form>
        <DataTable columns={columns} data={products.data?.items ?? []} empty="No products synced or created yet." />
      </div>
    </section>
  );
}
