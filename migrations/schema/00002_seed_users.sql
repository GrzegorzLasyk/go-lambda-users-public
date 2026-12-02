INSERT INTO public.users (name, email)
VALUES
    ('John', 'john@example.com'),
    ('Alice', 'alice@example.com'),
    ('Bob', 'bob@example.com')
    ON CONFLICT (email) DO NOTHING;
