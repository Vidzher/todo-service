create schema if not exists todo;

create table if not exists todo.user_roles(
    id serial primary key,
    role varchar(30) not null
);

insert into todo.user_roles(role)
values
    ('viewer'),
    ('editor'),
    ('owner');

create table if not exists todo.users(
    id serial primary key,
    name varchar(100) not null,
    email varchar(255) unique not null,
    password_hash varchar(255) not null,
    role_id integer not null references todo.user_roles(id)
);

create table if not exists todo.lists (
    id serial primary key,
    name varchar(255) not null,
    created_at timestamptz not null default now(),
    modified_at timestamptz not null default now(),
    owner_id integer not null references todo.users(id)
);

create table if not exists todo.list_members (
    id serial primary key,
    list_id integer not null references todo.lists(id),
    member_id integer not null references todo.users(id)
);
