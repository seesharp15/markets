create table if not exists exchanges (
  id serial primary key,
  name text unique not null,
  type text not null,
  created_at timestamptz default now()
);

create table if not exists api_keys (
  id serial primary key,
  exchange_id int references exchanges(id),
  user_id uuid not null,
  label text,
  enc_key bytea not null,
  created_at timestamptz default now()
);

create table if not exists strategies (
  id uuid primary key,
  name text not null,
  version text not null,
  dag_json jsonb not null,
  code_hash text not null,
  created_at timestamptz default now()
);

create table if not exists strategy_runs (
  id uuid primary key,
  strategy_id uuid references strategies(id),
  mode text not null,
  status text not null,
  started_at timestamptz,
  ended_at timestamptz,
  params jsonb,
  notes text
);

create table if not exists orders (
  id uuid primary key,
  client_id text not null unique,
  strategy_run_id uuid references strategy_runs(id),
  venue text not null,
  symbol text not null,
  side text not null,
  type text not null,
  price numeric,
  size numeric not null,
  state text not null,
  reason text,
  placed_at timestamptz,
  updated_at timestamptz default now()
);

create table if not exists fills (
  id uuid primary key,
  client_id text not null,
  venue text not null,
  symbol text not null,
  price numeric not null,
  size numeric not null,
  fee numeric default 0,
  liquidity text,
  fill_ts timestamptz not null,
  constraint fk_order foreign key (client_id) references orders(client_id)
);

create table if not exists positions (
  id uuid primary key,
  strategy_run_id uuid references strategy_runs(id),
  venue text not null,
  symbol text not null,
  qty numeric not null,
  avg_price numeric not null,
  unrealized_pnl numeric default 0,
  realized_pnl numeric default 0,
  updated_at timestamptz default now(),
  unique(strategy_run_id, venue, symbol)
);

create table if not exists pnl_snapshots (
  id bigserial primary key,
  strategy_run_id uuid references strategy_runs(id),
  ts timestamptz not null,
  equity numeric not null,
  unrealized numeric not null,
  realized numeric not null
);

create table if not exists audit_logs (
  id bigserial primary key,
  actor uuid,
  action text not null,
  context jsonb,
  created_at timestamptz default now()
);
