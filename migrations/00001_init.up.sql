Create table if not exists books
(
    id           serial primary key,
    title        varchar(255),
    created_at   timestamp,
    updated_at   timestamp,
    published_at timestamp
);