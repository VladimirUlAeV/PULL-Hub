
create table if not exists downloadstate(
    id text primary key,
    info text not null default "",
    dstatus integer not null default 0,
    total integer not null default 0,
    completed integer not null default 0,
    dir text not null default "",
    created integer not null default 0
);

create table if not exists downloadfile(
    fileid text primary key,
    stateid text not null default "",
    info text not null default "",
    dstatus integer not null default 0,
    progress real not null default 0.0,
    speed text not null default "",
    err text not null default "",

    foreign key (stateid) references downloadstate(id) on delete cascade
);