SELECT left(regexp_replace(query, '\s+', ' ', 'g'), 75) AS query, calls, round(mean_exec_time::numeric, 3) AS mean_ms, rows
FROM pg_stat_statements
WHERE query LIKE 'SELECT id, title%'
ORDER BY total_exec_time DESC LIMIT 5;
