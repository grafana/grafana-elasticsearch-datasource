package elasticsearch

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/grafana/grafana-plugin-sdk-go/data"

	es "github.com/grafana/grafana-elasticsearch-datasource/pkg/elasticsearch/client"
)

// logsResponseProcessor handles processing of logs query responses
type logsResponseProcessor struct {
	logger log.Logger
}

// newLogsResponseProcessor creates a new logs response processor
func newLogsResponseProcessor(logger log.Logger) *logsResponseProcessor {
	return &logsResponseProcessor{
		logger: logger,
	}
}

// processLogsResponse processes logs query responses
func (p *logsResponseProcessor) processLogsResponse(res *es.SearchResponse, target *Query, configuredFields es.ConfiguredFields, dataplaneEnabled bool, queryRes *backend.DataResponse) error {
	propNames := make(map[string]bool)
	docs := make([]map[string]interface{}, len(res.Hits.Hits))
	// metadataKeys[i] records the keys in docs[i] that hit["fields"] returned
	// and _source does not carry (runtime and doc-value-only fields). Only
	// populated when the dataplane toggle is on; consumed by
	// buildLogLinesCanonicalFields to tag those keys as "Metadata" in labelTypes.
	var metadataKeys []map[string]struct{}
	// rowIDs[i] is the canonical log-line id for hit i, <_index>#<_id>. It is
	// kept apart from doc["id"] so that a document's own `id` attribute stays
	// a label and cannot make two rows share an id.
	var rowIDs []string
	if dataplaneEnabled {
		metadataKeys = make([]map[string]struct{}, len(res.Hits.Hits))
		rowIDs = make([]string, len(res.Hits.Hits))
	}
	searchWords := make(map[string]bool)

	for hitIdx, hit := range res.Hits.Hits {
		var flattened map[string]interface{}
		var sourceString string
		if source, ok := hit["_source"].(map[string]interface{}); ok {
			flattened = flatten(source, 10)
			sourceMarshalled, err := json.Marshal(flattened)
			if err != nil {
				return err
			}
			sourceString = string(sourceMarshalled)
		}

		doc := map[string]interface{}{
			"_id":       hit["_id"],
			"_type":     hit["_type"],
			"_index":    hit["_index"],
			"sort":      hit["sort"],
			"highlight": hit["highlight"],
			// In case of logs query we want to have the raw source as a string field so it can be visualized in logs panel
			"_source": sourceString,
		}

		for k, v := range flattened {
			doc[k] = v

			if configuredFields.LogLevelField != "" && k == configuredFields.LogLevelField {
				doc["level"] = v
			}
		}

		if hit["fields"] != nil {
			source, ok := hit["fields"].(map[string]interface{})
			if ok {
				var fieldsOrigin map[string]struct{}
				if dataplaneEnabled {
					fieldsOrigin = make(map[string]struct{}, len(source))
				}
				for k, v := range source {
					doc[k] = unwrapFieldValue(v)
					// A key that _source also carries is a document field the
					// fields API merely echoed (every field is requested under
					// "Include runtime fields"); only keys the document itself
					// lacks are metadata.
					if _, inSource := flattened[k]; dataplaneEnabled && !inSource {
						fieldsOrigin[k] = struct{}{}
					}
				}
				if dataplaneEnabled {
					metadataKeys[hitIdx] = fieldsOrigin
				}
			}
		}

		if dataplaneEnabled {
			rowIDs[hitIdx] = fmt.Sprintf("%v#%v", doc["_index"], doc["_id"])
		} else if _, ok := doc["id"]; !ok {
			// Legacy frames expose the same identity as an `id` column, but only
			// when the document has no `id` of its own.
			doc["id"] = fmt.Sprintf("%v#%v", doc["_index"], doc["_id"])
		}

		for key := range doc {
			propNames[key] = true
		}

		// Process highlight to searchWords
		if highlights, ok := doc["highlight"].(map[string]interface{}); ok {
			for _, highlight := range highlights {
				if highlightList, ok := highlight.([]interface{}); ok {
					for _, highlightValue := range highlightList {
						str := fmt.Sprintf("%v", highlightValue)
						matches := searchWordsRegex.FindAllStringSubmatch(str, -1)

						for _, v := range matches {
							searchWords[v[1]] = true
						}
					}
				}
			}
		}

		docs[hitIdx] = doc
	}

	sortedPropNames := sortPropNames(propNames, configuredFields, true)
	fields := processDocsToDataFrameFields(docs, sortedPropNames, configuredFields, !dataplaneEnabled)

	if dataplaneEnabled {
		canonical := buildLogLinesCanonicalFields(docs, rowIDs, configuredFields, metadataKeys)
		fields = prependLogLinesCanonicalFields(canonical, fields)
	}

	frames := data.Frames{}
	frame := data.NewFrame("", fields...)
	setPreferredVisType(frame, data.VisTypeLogs)
	if dataplaneEnabled {
		setLogLinesFrameMeta(frame)
	}

	var total int
	if res.Hits.Total != nil {
		total = res.Hits.Total.Value
	}
	setLogsCustomMeta(frame, searchWords, stringToIntWithDefaultValue(target.Metrics[0].Settings.Get("limit").MustString(), defaultSize), total)
	frames = append(frames, frame)
	queryRes.Frames = frames

	p.logger.Debug("Processed log query response", "fieldsLength", len(frame.Fields))
	return nil
}

// setLogsCustomMeta sets custom metadata for logs frames
func setLogsCustomMeta(frame *data.Frame, searchWords map[string]bool, limit, total int) {
	searchWordsList := make([]string, 0, len(searchWords))
	for searchWord := range searchWords {
		searchWordsList = append(searchWordsList, searchWord)
	}
	sort.Strings(searchWordsList)

	if frame.Meta == nil {
		frame.Meta = &data.FrameMeta{}
	}

	frame.Meta.Custom = map[string]interface{}{
		"searchWords": searchWordsList,
		"limit":       limit,
		"total":       total,
	}
}
