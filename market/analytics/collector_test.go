package analytics

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func makeTags(count int) []MetricTag {
	tags := make([]MetricTag, 0, count)
	for i := 0; i < count; i++ {
		tags = append(tags, MetricTag{
			Key:   "tag_" + strconv.Itoa(i),
			Value: "value",
		})
	}
	return tags
}

func TestRecordAcceptsSamplesWithinDefaultTagLimit(t *testing.T) {
	collector := NewCollector()

	ok := collector.Record(MetricSample{
		Name:      "orders_total",
		Type:      MetricTypeCounter,
		Value:     1,
		Timestamp: time.Unix(100, 0),
		Tags:      makeTags(DefaultMaxTagCardinality),
	})

	if !ok {
		t.Fatal("expected sample at the default tag limit to be recorded")
	}
	stats := collector.Stats()
	if stats.BufferedSamples != 1 {
		t.Fatalf("expected 1 buffered sample, got %d", stats.BufferedSamples)
	}
	if stats.Dropped != 0 {
		t.Fatalf("expected no dropped samples, got %d", stats.Dropped)
	}
	if stats.TagCardinalityLimit != DefaultMaxTagCardinality {
		t.Fatalf("expected default tag limit %d, got %d", DefaultMaxTagCardinality, stats.TagCardinalityLimit)
	}
}

func TestRecordRejectsSamplesAboveDefaultTagLimit(t *testing.T) {
	collector := NewCollector()

	ok := collector.Record(MetricSample{
		Name:      "orders_total",
		Type:      MetricTypeCounter,
		Value:     1,
		Timestamp: time.Unix(100, 0),
		Tags:      makeTags(DefaultMaxTagCardinality + 1),
	})

	if ok {
		t.Fatal("expected high-cardinality sample to be rejected")
	}
	stats := collector.Stats()
	if stats.BufferedSamples != 0 {
		t.Fatalf("expected no buffered samples, got %d", stats.BufferedSamples)
	}
	if stats.Dropped != 1 {
		t.Fatalf("expected one dropped sample, got %d", stats.Dropped)
	}
	if !strings.Contains(stats.LastDropReason, "tag cardinality exceeded") {
		t.Fatalf("expected tag-cardinality drop reason, got %q", stats.LastDropReason)
	}
}

func TestRecordUsesCustomTagCardinalityLimit(t *testing.T) {
	collector := NewCollector().WithMaxTagCardinality(2)

	ok := collector.Record(MetricSample{
		Name:      "latency_ms",
		Type:      MetricTypeTimer,
		Value:     42,
		Timestamp: time.Unix(100, 0),
		Tags:      makeTags(2),
	})
	if !ok {
		t.Fatal("expected sample at custom tag limit to be recorded")
	}

	ok = collector.Record(MetricSample{
		Name:      "latency_ms",
		Type:      MetricTypeTimer,
		Value:     42,
		Timestamp: time.Unix(101, 0),
		Tags:      makeTags(3),
	})
	if ok {
		t.Fatal("expected sample above custom tag limit to be rejected")
	}

	stats := collector.Stats()
	if stats.BufferedSamples != 1 {
		t.Fatalf("expected one accepted sample buffered, got %d", stats.BufferedSamples)
	}
	if stats.Dropped != 1 {
		t.Fatalf("expected one rejected sample, got %d", stats.Dropped)
	}
	if stats.TagCardinalityLimit != 2 {
		t.Fatalf("expected custom tag limit 2, got %d", stats.TagCardinalityLimit)
	}
}

func TestInvalidCustomTagCardinalityFallsBackToDefault(t *testing.T) {
	collector := NewCollector().WithMaxTagCardinality(0)

	if got := collector.Stats().TagCardinalityLimit; got != DefaultMaxTagCardinality {
		t.Fatalf("expected invalid custom limit to fall back to %d, got %d", DefaultMaxTagCardinality, got)
	}
}
