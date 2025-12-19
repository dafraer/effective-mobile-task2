CREATE TABLE IF NOT EXISTS subscriptions (
		id UUID PRIMARY KEY,
        service_name VARCHAR,
        price BIGINT NOT NULL CHECK (price >= 0),
		user_id UUID,
		start_date DATE,
		end_date DATE
);

CREATE INDEX subscriptions_start_date_idx ON subscriptions (start_date);
CREATE INDEX subscriptions_user_id_start_date_idx ON subscriptions (user_id, start_date);
CREATE INDEX subscriptions_service_name_start_date_idx ON subscriptions (service_name, start_date);
