package metrics

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
)

type pgxPoolCollector struct {
	pool *pgxpool.Pool

	acquired     *prometheus.Desc
	idle         *prometheus.Desc
	total        *prometheus.Desc
	max          *prometheus.Desc
	empty        *prometheus.Desc
	duration     *prometheus.Desc
	acquireCount *prometheus.Desc
}

func NewPgxPoolCollector(pool *pgxpool.Pool) prometheus.Collector {
	return &pgxPoolCollector{
		pool: pool,

		acquired: prometheus.NewDesc(
			"db_pool_acquired_connections",
			"Number of currently acquired PostgreSQL connections.",
			nil, nil,
		),
		idle: prometheus.NewDesc(
			"db_pool_idle_connections",
			"Number of idle PostgreSQL connections.",
			nil, nil,
		),
		total: prometheus.NewDesc(
			"db_pool_total_connections",
			"Total PostgreSQL connections in the pool.",
			nil, nil,
		),
		max: prometheus.NewDesc(
			"db_pool_max_connections",
			"Maximum PostgreSQL connections configured.",
			nil, nil,
		),
		empty: prometheus.NewDesc(
			"db_pool_empty_acquire_total",
			"Number of acquires that waited for a connection.",
			nil, nil,
		),
		duration: prometheus.NewDesc(
			"db_pool_acquire_duration_seconds_total",
			"Total time spent acquiring PostgreSQL connections.",
			nil, nil,
		),
		acquireCount: prometheus.NewDesc(
			"db_pool_acquire_total",
			"Total number of successful PostgreSQL connection acquires.",
			nil, nil,
		),
	}
}

func (c *pgxPoolCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.acquired
	ch <- c.idle
	ch <- c.total
	ch <- c.max
	ch <- c.empty
	ch <- c.duration
	ch <- c.acquireCount
}

func (c *pgxPoolCollector) Collect(ch chan<- prometheus.Metric) {
	s := c.pool.Stat()

	ch <- prometheus.MustNewConstMetric(
		c.acquired, prometheus.GaugeValue, float64(s.AcquiredConns()),
	)
	ch <- prometheus.MustNewConstMetric(
		c.idle, prometheus.GaugeValue, float64(s.IdleConns()),
	)
	ch <- prometheus.MustNewConstMetric(
		c.total, prometheus.GaugeValue, float64(s.TotalConns()),
	)
	ch <- prometheus.MustNewConstMetric(
		c.max, prometheus.GaugeValue, float64(s.MaxConns()),
	)
	ch <- prometheus.MustNewConstMetric(
		c.empty, prometheus.CounterValue, float64(s.EmptyAcquireCount()),
	)
	ch <- prometheus.MustNewConstMetric(
		c.duration, prometheus.CounterValue, s.AcquireDuration().Seconds(),
	)
	ch <- prometheus.MustNewConstMetric(
		c.acquireCount,
		prometheus.CounterValue,
		float64(s.AcquireCount()),
	)
}
