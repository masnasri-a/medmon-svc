package elastic

import (
	"time"
)

type NewsDocument struct {
	Index               string    `json:"_index"`
	ID                  string    `json:"_id"`
	Score               float64   `json:"_score"`
	Title               string    `json:"title"`
	Author              string    `json:"author"`
	PublishDate         string    `json:"publish_date"`
	HeadlineImage       string    `json:"headline_image"`
	Content             string    `json:"content"`
	URL                 string    `json:"url"`
	Source              string    `json:"source"`
	ExtractedAt         time.Time `json:"extracted_at"`
	Tags                []string  `json:"tags"`
	KafkaTimestamp      time.Time `json:"kafka_timestamp"`
	ProducerVersion     string    `json:"producer_version"`
	CleanedText         string    `json:"cleaned_text"`
	Summary             string    `json:"summary"`
	Language            string    `json:"language"`
	FlowType            string    `json:"flow_type"`
	CleanedTimestamp    float64   `json:"cleaned_timestamp"`
	Sentiment           string    `json:"sentiment"`
	SentimentConfidence float64   `json:"sentiment_confidence"`
	Emotion             string    `json:"emotion"`
	EmotionConfidence   float64   `json:"emotion_confidence"`
}

type SearchRequest struct {
	Query     string   `json:"query"`
	StartDate string   `json:"start_date,omitempty"`
	EndDate   string   `json:"end_date,omitempty"`
	Sources   []string `json:"sources,omitempty"`
	Sentiment string   `json:"sentiment,omitempty"`
	Page      int      `json:"page,omitempty"`
	PageSize  int      `json:"page_size,omitempty"`
}

type SearchResponse struct {
	Total    int            `json:"total"`
	Hits     []NewsDocument `json:"hits"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

type AggregationBucket struct {
	Key         string `json:"key"`
	DocCount    int64  `json:"doc_count"`
	KeyAsString string `json:"key_as_string,omitempty"`
}

type TrendResponse struct {
	Buckets []AggregationBucket `json:"buckets"`
}

type SentimentResponse struct {
	Positive int64 `json:"positive"`
	Negative int64 `json:"negative"`
	Neutral  int64 `json:"neutral"`
}
