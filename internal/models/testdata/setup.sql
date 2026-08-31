CREATE TABLE snippets(
    id int generated always as identity primary key,
    title text not null,
    content text not null,
    created TIMESTAMP not null,
    expires TIMESTAMP not null
);

create index idx_snippets_created on snippets(created);

CREATE TABLE users(
    id int generated always as identity primary key,
    name VARCHAR(255) not null,
    email VARCHAR(255) unique not null,
    hashed_password CHAR(60) not null,
    created TIMESTAMP not null
);

insert into users(name,email,hashed_password,created) values(
    'Alice Jones',
    'alice@example.com',
    '$2a$12$NuTjWXm3KKntReFwyBVHyuf/to.HEwTy.eS206TNfkGfr6HzGJSWG',
    '2026-08-31 10:00:00'    
);
