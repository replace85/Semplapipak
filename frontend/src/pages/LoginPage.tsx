import { useMutation } from '@tanstack/react-query';
import { useForm } from '@tanstack/react-form';
import { useNavigate } from '@tanstack/react-router';

import { endpoints } from '../api/endpoints';
import { queryClient } from '../query/client';
import { keys } from '../query/keys';
import { loginSchema } from '../forms/schemas';

export function LoginPage() {
  const navigate = useNavigate();
  const login = useMutation({
    mutationFn: endpoints.login,
    onSuccess: (user) => {
      queryClient.setQueryData(keys.me, user);
      navigate({ to: '/' });
    },
  });

  const form = useForm({
    defaultValues: { email: '', password: '' },
    onSubmit: async ({ value }) => {
      const parsed = loginSchema.safeParse(value);
      if (parsed.success) await login.mutateAsync(parsed.data);
    },
  });

  return (
    <section className="authPanel">
      <div>
        <p className="eyebrow">Agency operations</p>
        <h1>TikTok Shop stock, order, and forecast control</h1>
      </div>
      <form
        className="form"
        onSubmit={(event) => {
          event.preventDefault();
          form.handleSubmit();
        }}
      >
        <form.Field name="email">
          {(field) => (
            <label>
              Email
              <input value={field.state.value} onChange={(event) => field.handleChange(event.target.value)} type="email" autoComplete="email" />
            </label>
          )}
        </form.Field>
        <form.Field name="password">
          {(field) => (
            <label>
              Password
              <input value={field.state.value} onChange={(event) => field.handleChange(event.target.value)} type="password" autoComplete="current-password" />
            </label>
          )}
        </form.Field>
        {login.isError ? <p className="fieldError">Invalid email or password.</p> : null}
        <button disabled={login.isPending}>{login.isPending ? 'Signing in...' : 'Sign in'}</button>
      </form>
    </section>
  );
}
