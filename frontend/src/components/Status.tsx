export function LoadingState({ label = 'Loading' }: { label?: string }) {
  return <div className="state">{label}...</div>;
}

export function ErrorState({ message = 'Something went wrong' }: { message?: string }) {
  return <div className="state error">{message}</div>;
}
