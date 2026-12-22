-- Table: jwk
create table jwk
(
    id          uuid         not null,
    kty         varchar(255) not null,
    use         varchar(255) not null,
    alg         varchar(255) not null,
    public_key  bytea        not null,
    private_key bytea        not null,
    active      boolean      not null,
    created_at  timestamptz  not null,
    expires_at  timestamptz  not null
);

alter table jwk
    add constraint pk_jwk primary key (id);
