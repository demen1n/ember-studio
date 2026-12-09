export const envs = ['dev', 'test', 'prod'] as const;

export type Env = (typeof envs)[number];

export const envLabel: Record<Env, string> = {
  dev: 'dev',
  test: 'test',
  prod: 'PROD',
};

export function asEnv(s: string): Env {
  return (envs as readonly string[]).includes(s) ? (s as Env) : 'dev';
}
