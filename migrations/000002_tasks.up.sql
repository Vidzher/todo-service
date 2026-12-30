create table if not exists todo.task_priorities(
    id serial primary key,
    priority varchar(50) not null
);

insert into todo.task_priorities(priority)
values 
    ('Low'),
    ('Medium'),
    ('High');

create table if not exists todo.tasks(
    id serial primary key,
    title varchar(250) not null,
    is_completed boolean not null default false,
    completed_at timestamptz,
    created_at timestamptz not null default now(),
    deadline timestamptz not null check(deadline > created_at),
    priority_id integer not null references todo.task_priorities(id),
    list_id integer not null references todo.lists(id)
);
