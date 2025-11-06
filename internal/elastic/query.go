package elastic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Service interface {
	Search(ctx context.Context, req SearchRequest) (*SearchResponse, error)
	GetTrend(ctx context.Context, startDate, endDate string, keyword string) (*TrendResponse, error)
	GetSentimentDistribution(ctx context.Context, startDate, endDate string, keyword string) (*SentimentResponse, error)
	GetTopSources(ctx context.Context, startDate, endDate string, keyword string, limit int) ([]AggregationBucket, error)
}

type service struct {
	client *Client
}

func NewService(client *Client) Service {
	return &service{client: client}
}

func (s *service) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	from := (req.Page - 1) * req.PageSize

	// Build query
	query := map[string]interface{}{
		"bool": map[string]interface{}{
			"must": []interface{}{},
		},
	}

	must := query["bool"].(map[string]interface{})["must"].([]interface{})

	// Add search query
	if req.Query != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  req.Query,
				"fields": []string{"title^3", "content", "cleaned_text", "summary"},
			},
		})
	}

	// Add date range filter
	if req.StartDate != "" || req.EndDate != "" {
		rangeFilter := map[string]interface{}{
			"range": map[string]interface{}{
				"extracted_at": map[string]interface{}{},
			},
		}
		if req.StartDate != "" {
			rangeFilter["range"].(map[string]interface{})["extracted_at"].(map[string]interface{})["gte"] = req.StartDate
		}
		if req.EndDate != "" {
			rangeFilter["range"].(map[string]interface{})["extracted_at"].(map[string]interface{})["lte"] = req.EndDate
		}
		must = append(must, rangeFilter)
	}

	// Add sentiment filter
	if req.Sentiment != "" {
		must = append(must, map[string]interface{}{
			"term": map[string]interface{}{
				"sentiment.keyword": req.Sentiment,
			},
		})
	}

	// Add sources filter
	if len(req.Sources) > 0 {
		must = append(must, map[string]interface{}{
			"terms": map[string]interface{}{
				"source.keyword": req.Sources,
			},
		})
	}

	query["bool"].(map[string]interface{})["must"] = must

	searchBody := map[string]interface{}{
		"query": query,
		"from":  from,
		"size":  req.PageSize,
		"sort": []map[string]interface{}{
			{"extracted_at": map[string]string{"order": "desc"}},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(searchBody); err != nil {
		return nil, err
	}

	// Get index pattern
	indexPattern := s.getIndexPattern()

	// Perform search
	res, err := s.client.GetES().Search(
		s.client.GetES().Search.WithContext(ctx),
		s.client.GetES().Search.WithIndex(indexPattern),
		s.client.GetES().Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	hits := result["hits"].(map[string]interface{})
	total := int(hits["total"].(map[string]interface{})["value"].(float64))
	documents := hits["hits"].([]interface{})

	newsDocuments := make([]NewsDocument, 0, len(documents))
	for _, doc := range documents {
		docMap := doc.(map[string]interface{})
		source := docMap["_source"].(map[string]interface{})

		newsDoc := NewsDocument{
			Index: docMap["_index"].(string),
			ID:    docMap["_id"].(string),
		}
		if score, ok := docMap["_score"].(float64); ok {
			newsDoc.Score = score
		}

		// Map source fields
		if v, ok := source["title"].(string); ok {
			newsDoc.Title = v
		}
		if v, ok := source["author"].(string); ok {
			newsDoc.Author = v
		}
		if v, ok := source["publish_date"].(string); ok {
			newsDoc.PublishDate = v
		}
		if v, ok := source["url"].(string); ok {
			newsDoc.URL = v
		}
		if v, ok := source["source"].(string); ok {
			newsDoc.Source = v
		}
		if v, ok := source["summary"].(string); ok {
			newsDoc.Summary = v
		}
		if v, ok := source["sentiment"].(string); ok {
			newsDoc.Sentiment = v
		}
		if v, ok := source["emotion"].(string); ok {
			newsDoc.Emotion = v
		}

		newsDocuments = append(newsDocuments, newsDoc)
	}

	return &SearchResponse{
		Total:    total,
		Hits:     newsDocuments,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func (s *service) GetTrend(ctx context.Context, startDate, endDate string, keyword string) (*TrendResponse, error) {
	query := s.buildBaseQuery(startDate, endDate, keyword)

	searchBody := map[string]interface{}{
		"size":  0,
		"query": query,
		"aggs": map[string]interface{}{
			"trend_per_day": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "extracted_at",
					"calendar_interval": "day",
					"format":            "yyyy-MM-dd",
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(searchBody); err != nil {
		return nil, err
	}

	indexPattern := s.getIndexPattern()
	res, err := s.client.GetES().Search(
		s.client.GetES().Search.WithContext(ctx),
		s.client.GetES().Search.WithIndex(indexPattern),
		s.client.GetES().Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	trendData := aggs["trend_per_day"].(map[string]interface{})
	buckets := trendData["buckets"].([]interface{})

	aggBuckets := make([]AggregationBucket, 0, len(buckets))
	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		aggBuckets = append(aggBuckets, AggregationBucket{
			KeyAsString: bucket["key_as_string"].(string),
			DocCount:    int64(bucket["doc_count"].(float64)),
		})
	}

	return &TrendResponse{Buckets: aggBuckets}, nil
}

func (s *service) GetSentimentDistribution(ctx context.Context, startDate, endDate string, keyword string) (*SentimentResponse, error) {
	query := s.buildBaseQuery(startDate, endDate, keyword)

	searchBody := map[string]interface{}{
		"size":  0,
		"query": query,
		"aggs": map[string]interface{}{
			"sentiments": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "sentiment.keyword",
					"size":  10,
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(searchBody); err != nil {
		return nil, err
	}

	indexPattern := s.getIndexPattern()
	res, err := s.client.GetES().Search(
		s.client.GetES().Search.WithContext(ctx),
		s.client.GetES().Search.WithIndex(indexPattern),
		s.client.GetES().Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	sentimentData := aggs["sentiments"].(map[string]interface{})
	buckets := sentimentData["buckets"].([]interface{})

	response := &SentimentResponse{}
	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		key := strings.ToLower(bucket["key"].(string))
		count := int64(bucket["doc_count"].(float64))

		switch key {
		case "positif", "positive":
			response.Positive = count
		case "negatif", "negative":
			response.Negative = count
		case "netral", "neutral":
			response.Neutral = count
		}
	}

	return response, nil
}

func (s *service) GetTopSources(ctx context.Context, startDate, endDate string, keyword string, limit int) ([]AggregationBucket, error) {
	if limit == 0 {
		limit = 10
	}

	query := s.buildBaseQuery(startDate, endDate, keyword)

	searchBody := map[string]interface{}{
		"size":  0,
		"query": query,
		"aggs": map[string]interface{}{
			"top_sources": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "source.keyword",
					"size":  limit,
					"order": map[string]string{"_count": "desc"},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(searchBody); err != nil {
		return nil, err
	}

	indexPattern := s.getIndexPattern()
	res, err := s.client.GetES().Search(
		s.client.GetES().Search.WithContext(ctx),
		s.client.GetES().Search.WithIndex(indexPattern),
		s.client.GetES().Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	aggs := result["aggregations"].(map[string]interface{})
	sourceData := aggs["top_sources"].(map[string]interface{})
	buckets := sourceData["buckets"].([]interface{})

	aggBuckets := make([]AggregationBucket, 0, len(buckets))
	for _, b := range buckets {
		bucket := b.(map[string]interface{})
		aggBuckets = append(aggBuckets, AggregationBucket{
			Key:      bucket["key"].(string),
			DocCount: int64(bucket["doc_count"].(float64)),
		})
	}

	return aggBuckets, nil
}

func (s *service) buildBaseQuery(startDate, endDate, keyword string) map[string]interface{} {
	must := []interface{}{}

	if keyword != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  keyword,
				"fields": []string{"title^3", "content", "cleaned_text"},
			},
		})
	}

	if startDate != "" || endDate != "" {
		rangeFilter := map[string]interface{}{
			"range": map[string]interface{}{
				"extracted_at": map[string]interface{}{},
			},
		}
		if startDate != "" {
			rangeFilter["range"].(map[string]interface{})["extracted_at"].(map[string]interface{})["gte"] = startDate
		}
		if endDate != "" {
			rangeFilter["range"].(map[string]interface{})["extracted_at"].(map[string]interface{})["lte"] = endDate
		}
		must = append(must, rangeFilter)
	}

	if len(must) == 0 {
		return map[string]interface{}{
			"match_all": map[string]interface{}{},
		}
	}

	return map[string]interface{}{
		"bool": map[string]interface{}{
			"must": must,
		},
	}
}

func (s *service) getIndexPattern() string {
	now := time.Now()
	// Search in current and previous 2 months
	indices := []string{}
	for i := 0; i < 3; i++ {
		date := now.AddDate(0, -i, 0)
		index := fmt.Sprintf("%s-%d-%02d", s.client.GetIndexPrefix(), date.Year(), date.Month())
		indices = append(indices, index)
	}
	return strings.Join(indices, ",")
}
