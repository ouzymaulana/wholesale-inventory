-- Check: a store cannot point at another store's data.
-- Run from the repo root:
--   docker compose exec -T db psql -U app -d stokgrosir -v ON_ERROR_STOP=0 < backend/scripts/check_isolation.sql
-- Everything runs inside a transaction that is rolled back, so no data is left behind.

begin;

insert into stores (name) values ('Store A'), ('Store B');
insert into categories (store_id, name)
  values ((select id from stores where name = 'Store A'), 'Minyak');

-- Same store: must succeed.
insert into products (store_id, category_id, name)
  values ((select id from stores where name = 'Store A'),
          (select id from categories where name = 'Minyak'),
          'Minyak goreng 2L');

-- Store B using store A's category: must fail with a foreign key error (23503).
insert into products (store_id, category_id, name)
  values ((select id from stores where name = 'Store B'),
          (select id from categories where name = 'Minyak'),
          'Minyak goreng 1L');

rollback;
