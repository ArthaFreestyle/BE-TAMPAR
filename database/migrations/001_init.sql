CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    monthly_income DECIMAL(15,2) NOT NULL,
    monthly_needs DECIMAL(15,2) NOT NULL,
    monthly_debt DECIMAL(15,2) NOT NULL,
    dependent_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE investment_targets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    ticker VARCHAR(20) NOT NULL,
    annual_return DECIMAL(5,4) NOT NULL
);

CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    item_name VARCHAR(255) NOT NULL,
    price DECIMAL(15,2) NOT NULL,
    input_type VARCHAR(10) NOT NULL,
    status VARCHAR(10) NOT NULL,
    llm_feedback TEXT NOT NULL,
    decision VARCHAR(10) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ DEFAULT NOW()
);
