package logs

import (
	"fmt"

	"go.opentelemetry.io/otel/attribute"
)

// flattenMapToAttributes converts a map to OpenTelemetry attributes with a given prefix.
// Each key becomes "prefix.key" (e.g. labels.node, standard_ref.spec).
func flattenMapToAttributes(m map[string]string, prefix string) []attribute.KeyValue {
	attrs := make([]attribute.KeyValue, 0, len(m))
	for key, value := range m {
		attrs = append(attrs, attribute.String(fmt.Sprintf("%s.%s", prefix, key), value))
	}
	return attrs
}
