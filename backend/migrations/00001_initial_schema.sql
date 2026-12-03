-- Initial schema for the wholesale grocery stock app.
--
-- Rules the database enforces:
-- 1. Stock is never edited. Every stock change is one row in stock_movements,
--    and stock = SUM(stock_movements.qty). Cancellations add reversing rows.
-- 2. Every store-owned table carries store_id. Composite foreign keys
--    (store_id, id) stop a row from pointing at another store's data.
--    The Go backend adds WHERE store_id = ... to every query.
-- 3. Money is whole rupiah (bigint). Quantities are whole units (bigint).
--    Only avg_cost (average cost per base unit) has decimals, and it is
--    computed in SQL, never in Go floats.

-- +goose Up

-- ============================================================
-- Stores and users
-- ============================================================

create table stores (
  id          bigint generated always as identity primary key,
  name        text not null,
  address     text,
  phone       text,
  status      text not null default 'active' check (status in ('active', 'inactive')),
  created_at  timestamptz not null default now()
);

create table users (
  id                  bigint generated always as identity primary key,
  store_id            bigint references stores (id),      -- null only for the platform admin
  name                text not null,
  email               text not null unique check (email = lower(email)),
  password_hash       text not null,                      -- bcrypt hash, never the password
  email_verified_at   timestamptz,
  role                text not null check (role in ('owner', 'cashier', 'admin')),
  active              boolean not null default true,
  created_at          timestamptz not null default now(),
  check ((role = 'admin') = (store_id is null))
);

-- ============================================================
-- Master data
-- ============================================================

create table locations (
  id        bigint generated always as identity primary key,
  store_id  bigint not null references stores (id),
  name      text not null,
  unique (store_id, name),
  unique (store_id, id)
);

create table categories (
  id        bigint generated always as identity primary key,
  store_id  bigint not null references stores (id),
  name      text not null,
  unique (store_id, name),
  unique (store_id, id)
);

create table products (
  id                   bigint generated always as identity primary key,
  store_id             bigint not null references stores (id),
  category_id          bigint,
  name                 text not null,
  base_unit            text not null default 'pcs',
  min_stock            bigint not null default 0 check (min_stock >= 0),
  avg_cost             numeric(14,4) not null default 0,   -- moving-average cost per base unit; owner-only
  price_review_needed  boolean not null default false,     -- set when the buy price rises
  active               boolean not null default true,
  unique (store_id, name),
  unique (store_id, id),
  foreign key (store_id, category_id) references categories (store_id, id)
);

create table product_units (
  id               bigint generated always as identity primary key,
  store_id         bigint not null references stores (id),
  product_id       bigint not null,
  name             text not null,                               -- pcs, lusin, dus
  qty_per_unit     bigint not null check (qty_per_unit > 0),    -- in base units; base unit = 1
  retail_price     bigint not null check (retail_price >= 0),
  wholesale_price  bigint check (wholesale_price >= 0),         -- null = use retail_price
  active           boolean not null default true,
  unique (product_id, name),
  unique (store_id, id),
  foreign key (store_id, product_id) references products (store_id, id)
);

create table customers (
  id                  bigint generated always as identity primary key,
  store_id            bigint not null references stores (id),
  name                text not null,
  phone               text,
  address             text,
  price_tier          text not null default 'retail' check (price_tier in ('retail', 'wholesale')),
  payment_terms_days  int not null default 7 check (payment_terms_days between 1 and 90),
  active              boolean not null default true,
  unique (store_id, id)
);

create table suppliers (
  id                  bigint generated always as identity primary key,
  store_id            bigint not null references stores (id),
  name                text not null,
  phone               text,
  payment_terms_days  int not null default 14 check (payment_terms_days between 0 and 14),
  active              boolean not null default true,
  unique (store_id, id)
);

-- ============================================================
-- Transactions
-- ============================================================

create table purchases (
  id           bigint generated always as identity primary key,
  store_id     bigint not null references stores (id),
  number       text not null,
  date         date not null default current_date,
  supplier_id  bigint not null,
  location_id  bigint not null,
  total        bigint not null check (total >= 0),
  due_date     date,                                   -- null = paid in full
  receipt_photo text,                                  -- file path under uploads/
  status       text not null default 'active' check (status in ('active', 'void')),
  created_by   bigint not null references users (id),
  client_uuid  uuid not null unique,                   -- a resend after a dropped connection is ignored
  created_at   timestamptz not null default now(),
  unique (store_id, number),
  unique (store_id, id),
  foreign key (store_id, supplier_id) references suppliers (store_id, id),
  foreign key (store_id, location_id) references locations (store_id, id)
);

create table purchase_items (
  id               bigint generated always as identity primary key,
  store_id         bigint not null references stores (id),
  purchase_id      bigint not null,
  product_unit_id  bigint not null,
  product_id       bigint not null,
  qty              bigint not null check (qty > 0),
  qty_per_unit     bigint not null check (qty_per_unit > 0),   -- copied at transaction time
  price            bigint not null check (price >= 0),         -- net buy price per unit
  subtotal         bigint not null,
  foreign key (store_id, purchase_id) references purchases (store_id, id),
  foreign key (store_id, product_unit_id) references product_units (store_id, id),
  foreign key (store_id, product_id) references products (store_id, id)
);

create table sales (
  id                    bigint generated always as identity primary key,
  store_id              bigint not null references stores (id),
  number                text not null,
  date                  date not null default current_date,
  customer_id           bigint,                                -- null = walk-in customer
  price_tier            text not null check (price_tier in ('retail', 'wholesale')),
  location_id           bigint not null,
  total                 bigint not null check (total >= 0),
  due_date              date,                                  -- null = paid in full
  credit_hold_override  boolean not null default false,        -- owner lifted the overdue-credit hold
  status                text not null default 'active' check (status in ('active', 'void')),
  cashier_id            bigint not null references users (id),
  client_uuid           uuid not null unique,
  created_at            timestamptz not null default now(),
  check (due_date is null or customer_id is not null),         -- credit needs a registered customer
  unique (store_id, number),
  unique (store_id, id),
  foreign key (store_id, customer_id) references customers (store_id, id),
  foreign key (store_id, location_id) references locations (store_id, id)
);

create table sale_items (
  id               bigint generated always as identity primary key,
  store_id         bigint not null references stores (id),
  sale_id          bigint not null,
  product_unit_id  bigint not null,
  product_id       bigint not null,
  qty              bigint not null check (qty > 0),
  qty_per_unit     bigint not null check (qty_per_unit > 0),
  price            bigint not null check (price >= 0),
  list_price       bigint not null,                    -- price from the product unit; differs = manual override
  avg_cost         numeric(14,4) not null,             -- cost per base unit at sale time; owner-only
  subtotal         bigint not null,
  unique (store_id, id),
  foreign key (store_id, sale_id) references sales (store_id, id),
  foreign key (store_id, product_unit_id) references product_units (store_id, id),
  foreign key (store_id, product_id) references products (store_id, id)
);

create table sales_returns (
  id           bigint generated always as identity primary key,
  store_id     bigint not null references stores (id),
  sale_id      bigint not null,
  date         date not null default current_date,
  total        bigint not null check (total >= 0),
  reason       text not null,
  created_by   bigint not null references users (id),
  client_uuid  uuid not null unique,
  created_at   timestamptz not null default now(),
  unique (store_id, id),
  foreign key (store_id, sale_id) references sales (store_id, id)
);

create table sales_return_items (
  id               bigint generated always as identity primary key,
  store_id         bigint not null references stores (id),
  sales_return_id  bigint not null,
  sale_item_id     bigint not null,                    -- unit, qty_per_unit and avg_cost come from the sale line
  qty              bigint not null check (qty > 0),
  subtotal         bigint not null,
  foreign key (store_id, sales_return_id) references sales_returns (store_id, id),
  foreign key (store_id, sale_item_id) references sale_items (store_id, id)
);

-- Instalments on supplier debt or customer credit.
-- method 'return' = a sales return that reduces a customer's credit.
-- Outstanding balance = transaction total - SUM(payments.amount).
create table payments (
  id           bigint generated always as identity primary key,
  store_id     bigint not null references stores (id),
  purchase_id  bigint,
  sale_id      bigint,
  date         date not null default current_date,
  amount       bigint not null check (amount > 0),
  method       text not null check (method in ('cash', 'transfer', 'return')),
  note         text,
  created_by   bigint not null references users (id),
  created_at   timestamptz not null default now(),
  check (num_nonnulls(purchase_id, sale_id) = 1),
  foreign key (store_id, purchase_id) references purchases (store_id, id),
  foreign key (store_id, sale_id) references sales (store_id, id)
);

create table stock_counts (
  id           bigint generated always as identity primary key,
  store_id     bigint not null references stores (id),
  date         date not null default current_date,
  location_id  bigint not null,
  note         text,
  created_by   bigint not null references users (id),
  created_at   timestamptz not null default now(),
  unique (store_id, id),
  foreign key (store_id, location_id) references locations (store_id, id)
);

create table stock_count_items (
  id              bigint generated always as identity primary key,
  store_id        bigint not null references stores (id),
  stock_count_id  bigint not null,
  product_id      bigint not null,
  system_qty      bigint not null,
  counted_qty     bigint not null check (counted_qty >= 0),
  reason          text not null check (length(trim(reason)) > 0),
  foreign key (store_id, stock_count_id) references stock_counts (store_id, id),
  foreign key (store_id, product_id) references products (store_id, id)
);

-- Stock card. The only place stock changes.
create table stock_movements (
  id           bigint generated always as identity primary key,
  store_id     bigint not null references stores (id),
  date         date not null,
  product_id   bigint not null,
  location_id  bigint not null,
  type         text not null check (type in
                 ('OPENING_BALANCE', 'PURCHASE', 'SALE', 'SALES_RETURN', 'ADJUSTMENT', 'VOID')),
  qty          bigint not null check (qty <> 0),          -- base units; + in, - out
  avg_cost     numeric(14,4) not null,
  ref_table    text,                                      -- source table, e.g. 'sales'
  ref_id       bigint,
  reason       text,
  created_by   bigint not null references users (id),
  created_at   timestamptz not null default now(),
  check (type <> 'ADJUSTMENT' or reason is not null),
  foreign key (store_id, product_id) references products (store_id, id),
  foreign key (store_id, location_id) references locations (store_id, id)
);

-- ============================================================
-- Other tables
-- ============================================================

create table operating_expenses (
  id          bigint generated always as identity primary key,
  store_id    bigint not null references stores (id),
  date        date not null default current_date,
  category    text not null check (category in ('electricity', 'salary', 'rent', 'transport', 'other')),
  amount      bigint not null check (amount > 0),
  note        text,
  created_by  bigint not null references users (id),
  created_at  timestamptz not null default now()
);

create table activity_logs (
  id          bigint generated always as identity primary key,
  store_id    bigint not null references stores (id),
  user_id     bigint not null references users (id),
  action      text not null,          -- e.g. 'change_price', 'void_sale', 'credit_hold_override'
  data        jsonb,
  created_at  timestamptz not null default now()
);

-- ============================================================
-- Indexes (unique constraints above already index their columns)
-- ============================================================

create index on stock_movements (store_id, product_id, location_id);
create index on stock_movements (store_id, date);
create index on sales (store_id, date);
create index on sales (store_id, customer_id) where due_date is not null;
create index on purchases (store_id, date);
create index on sale_items (sale_id);
create index on purchase_items (purchase_id);
create index on payments (sale_id);
create index on payments (purchase_id);
create index on product_units (product_id);
create index on operating_expenses (store_id, date);
-- ponytail: name search uses ILIKE on products.name; add pg_trgm + a GIN index if search gets slow.

-- ============================================================
-- Views (the Go backend still filters them by store_id)
-- ============================================================

-- Stock per product and location.
create view stock_levels as
select store_id, product_id, location_id, sum(qty) as qty
from stock_movements
group by store_id, product_id, location_id;

-- Outstanding customer credit.
create view receivables as
select s.id as sale_id, s.store_id, s.customer_id, s.date, s.due_date,
       s.total - coalesce(sum(p.amount), 0) as balance
from sales s
left join payments p on p.sale_id = s.id
where s.status = 'active' and s.due_date is not null
group by s.id;

-- Outstanding supplier debt.
create view payables as
select pu.id as purchase_id, pu.store_id, pu.supplier_id, pu.date, pu.due_date,
       pu.total - coalesce(sum(p.amount), 0) as balance
from purchases pu
left join payments p on p.purchase_id = pu.id
where pu.status = 'active' and pu.due_date is not null
group by pu.id;

-- +goose Down

drop view payables;
drop view receivables;
drop view stock_levels;
drop table activity_logs;
drop table operating_expenses;
drop table stock_movements;
drop table stock_count_items;
drop table stock_counts;
drop table payments;
drop table sales_return_items;
drop table sales_returns;
drop table sale_items;
drop table sales;
drop table purchase_items;
drop table purchases;
drop table suppliers;
drop table customers;
drop table product_units;
drop table products;
drop table categories;
drop table locations;
drop table users;
drop table stores;
