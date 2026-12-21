#!/bin/bash
set -euo pipefail

# Generate handlers from the OpenAPI specification using ogen-go.
go tool github.com/ogen-go/ogen/cmd/ogen --target api --clean openapi.yaml

# The browser Beacon API sends all content in text/plain even if the content is in JSON.
# As ogen-go validates the Content-Type header from our OpenAPI specification, this is a
# workaround to patch api/oas_request_decoders_gen.go to add text/plain to the list of
# accepted content types for the /event/hit endpoint and still use the same JSON decoder.

# This runs perl and tracks the generated function for the /event/hit decoder, so the
# patch keeps targeting the right operation when ogen reorders the generated code after
# an OpenAPI change. It exits non-zero if the expected line is not found exactly once.
# perl is more portable across different systems compared to sed.
perl -i -pe '
	$in_event_hit_decoder = 0 if /^func /;
	$in_event_hit_decoder = 1 if /^func \(s \*Server\) decodePostEventHitRequest\(/;
	if ($in_event_hit_decoder && /^(\s*)case ct == "application\/json":$/) {
		$_ = "${1}case ct == \"application/json\", ct == \"text/plain\":\n";
		$patched++;
	}
	END { exit($patched == 1 ? 0 : 1) }
' ./api/oas_request_decoders_gen.go
