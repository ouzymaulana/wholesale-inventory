-- +goose Up
create table sessions (
  id_hash     bytea primary key,
  user_id     bigint not null references users(id) on delete cascade,
  created_at  timestamptz not null default now(),
  expires_at  timestamptz not null
);
create index on sessions (user_id);

create table email_tokens (
  hash        bytea primary key,
  user_id     bigint not null references users(id) on delete cascade,
  kind        text not null check (kind in ('verify_email', 'reset_password')),
  expires_at  timestamptz not null,
  used_at     timestamptz
);

-- +goose Down
drop table email_tokens;
drop table sessions;
