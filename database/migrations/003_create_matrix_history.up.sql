CREATE TABLE matrix_history (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL
        REFERENCES users(id)
        ON DELETE CASCADE,
    original_matrix JSONB NOT NULL,
    rotated_matrix JSONB NOT NULL,
    q_matrix JSONB NOT NULL,
    r_matrix JSONB NOT NULL,
    statistics JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT original_matrix_is_array
        CHECK (jsonb_typeof(original_matrix) = 'array'),
    CONSTRAINT rotated_matrix_is_array
        CHECK (jsonb_typeof(rotated_matrix) = 'array'),
    CONSTRAINT q_matrix_is_array
        CHECK (jsonb_typeof(q_matrix) = 'array'),
    CONSTRAINT r_matrix_is_array
        CHECK (jsonb_typeof(r_matrix) = 'array'),
    CONSTRAINT statistics_is_object
        CHECK (jsonb_typeof(statistics) = 'object')
);

CREATE INDEX matrix_history_user_id_idx
ON matrix_history(user_id);

CREATE INDEX matrix_history_created_at_idx
ON matrix_history(created_at DESC);
