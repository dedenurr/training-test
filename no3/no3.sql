WITH reading_stats AS (
    SELECT
        a.id AS account_id,
        a.username,
        a.email,
        t.name AS tariff_name,
        r.amount,
        t.cost,
        COUNT(*) OVER (PARTITION BY a.id, t.name) AS tariff_count
    FROM accounts a
    JOIN readings r ON a.id = r.account_id
    JOIN tarrifs t ON r.tariff_id = t.id
),
most_frequent AS (
    SELECT DISTINCT account_id, tariff_name
    FROM reading_stats rs1
    WHERE tariff_count = (
        SELECT MAX(tariff_count)
        FROM reading_stats rs2
        WHERE rs2.account_id = rs1.account_id
    )
)
SELECT
    rs.username,
    rs.email,
    mf.tariff_name AS most_frequent_tariff,
    SUM(rs.amount) AS total_consumption,
    ROUND(SUM(rs.cost) / COUNT(*), 2) AS average_cost_per_reading
FROM reading_stats rs
JOIN most_frequent mf ON rs.account_id = mf.account_id
GROUP BY rs.username, rs.email, mf.tariff_name
ORDER BY rs.username ASC;
