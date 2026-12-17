#!/bin/bash
set -eu

# Generate handlers from the OpenAPI specification using ogen-go.
go tool github.com/ogen-go/ogen/cmd/ogen --target api --clean openapi.yaml

# Keep login compatible and accept the JSON sent as text/plain by sendBeacon.
# Match decoder names, not line numbers, and fail if ogen changes its output.
perl -i -pe '
    if (/^func /) {
        $decoder = /^func \(s \*Server\) decodePost(AuthLogin|EventHit)Request\(/ ? $1 : "";
    }
    if ($decoder && s{case ct == "application/json":}{case ct == "application/json", ct == "text/plain":}) {
        $patched{$decoder}++;
    }
    END {
        for (qw(AuthLogin EventHit)) {
            die "Expected one JSON decoder for $_\n" unless $patched{$_} == 1;
        }
    }
' ./api/oas_request_decoders_gen.go
