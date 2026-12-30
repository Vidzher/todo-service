alter table todo.lists
add constraint list_owner_name_unique
unique (name, owner_id);

alter table todo.list_members
add constraint list_member_unique
unique (list_id, member_id);