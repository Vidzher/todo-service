alter table todo.lists
drop constraint if exists list_owner_name_unique;

alter table todo.list_members
drop constraint if exists list_member_unique;