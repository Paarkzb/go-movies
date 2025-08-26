INSERT INTO users (id, name, email, password_hash, activated) VALUES (
    1,
    'all',
    'all@example.com',
    '$2a$10$uigq9deMPSSEhKYMQgLCd.y2ONwOAFDfv/CtlQnpk7PM.x6OPajgW',
    true
), (
    2,
    'read',
    'read@example.com',
    '$2a$10$uigq9deMPSSEhKYMQgLCd.y2ONwOAFDfv/CtlQnpk7PM.x6OPajgW',
    true
), (
    3,
    'write',
    'write@example.com',
    '$2a$10$uigq9deMPSSEhKYMQgLCd.y2ONwOAFDfv/CtlQnpk7PM.x6OPajgW',
    true
), (
    4,
    'empty',
    'empty@example.com',
    '$2a$10$uigq9deMPSSEhKYMQgLCd.y2ONwOAFDfv/CtlQnpk7PM.x6OPajgW',
    true
), (
    5,
    'inactive',
    'inactive@example.com',
    '$2a$10$uigq9deMPSSEhKYMQgLCd.y2ONwOAFDfv/CtlQnpk7PM.x6OPajgW',
    false
);

INSERT INTO users_permissions (user_id, permission_id) VALUES
    (1, 1),
    (1, 2),
    (2, 1),
    (3, 2);