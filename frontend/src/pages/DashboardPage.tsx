import { useMutation, useQuery } from '@tanstack/react-query';
import { useForm } from '@tanstack/react-form';

import { endpoints } from '../api/endpoints';
import { keys } from '../query/keys';
import { queryClient } from '../query/client';
import { LoadingState, ErrorState } from '../components/Status';
import { clientSchema } from '../forms/schemas';

export function DashboardPage() {
  const dashboard = useQuery({ queryKey: keys.dashboard, queryFn: endpoints.dashboard });
  const clients = useQuery({ queryKey: keys.clients, queryFn: endpoints.clients });
  const createClient = useMutation({
    mutationFn: endpoints.createClient,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: keys.clients });
      queryClient.invalidateQueries({ queryKey: keys.dashboard });
    },
  });
  const form = useForm({
    defaultValues: { name: '', shopCode: '', status: 'active' },
    onSubmit: async ({ value }) => {
      const parsed = clientSchema.safeParse(value);
      if (parsed.success) await createClient.mutateAsync(parsed.data);
    },
  });

  if (dashboard.isLoading) return <LoadingState />;
  if (dashboard.isError) return <ErrorState />;

  return (
    <section>
      <header className="pageHeader">
        <div>
          <p className="eyebrow">Operations overview</p>
          <h1>Agency control center</h1>
        </div>
      </header>
      <div className="metrics">
        {Object.entries(dashboard.data ?? {}).map(([key, value]) => (
          <div className="metric" key={key}>
            <span>{key}</span>
            <strong>{value}</strong>
          </div>
        ))}
      </div>
      <div className="split">
        <form className="form" onSubmit={(event) => { event.preventDefault(); form.handleSubmit(); }}>
          <h2>Add client shop</h2>
          <form.Field name="name">{(field) => <label>Client name<input value={field.state.value} onChange={(event) => field.handleChange(event.target.value)} /></label>}</form.Field>
          <form.Field name="shopCode">{(field) => <label>Shop code<input value={field.state.value} onChange={(event) => field.handleChange(event.target.value)} /></label>}</form.Field>
          <form.Field name="status">{(field) => <label>Status<select value={field.state.value} onChange={(event) => field.handleChange(event.target.value)}><option value="active">Active</option><option value="paused">Paused</option></select></label>}</form.Field>
          <button disabled={createClient.isPending}>{createClient.isPending ? 'Saving...' : 'Create client'}</button>
        </form>
        <div className="panel">
          <h2>Client shops</h2>
          {clients.data?.items.length ? clients.data.items.map((client) => <p key={client.id}>{client.name} <span>{client.shopCode}</span></p>) : <div className="empty">No client shops yet.</div>}
        </div>
      </div>
    </section>
  );
}
