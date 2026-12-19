// latestOnly runs an asynchronous job one at a time. Calls made while it runs
// become one more run after it, so the last call always sees the last state.
export function latestOnly(job: () => Promise<void>): () => void {
  let running = false;
  let again = false;
  const run = () => {
    if (running) {
      again = true;
      return;
    }
    running = true;
    void job().finally(() => {
      running = false;
      if (again) {
        again = false;
        run();
      }
    });
  };
  return run;
}
