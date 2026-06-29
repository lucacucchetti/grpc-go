/*
 *
 * Copyright 2026 gRPC authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 */

package grpc

import (
	"fmt"
	"testing"

	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/serviceconfig"
)

// benchResolverState builds a non-trivial resolver state (many addresses plus a
// parsed service config), approximating what a real DNS/xDS resolver reports
// for a large backend.
func benchResolverState(b *testing.B) resolver.State {
	b.Helper()
	addrs := make([]resolver.Address, 50)
	for i := range addrs {
		addrs[i] = resolver.Address{Addr: fmt.Sprintf("10.0.%d.%d:443", i/256, i%256)}
	}
	const scJSON = `{"methodConfig":[{"name":[{"service":"foo.Bar"}],` +
		`"retryPolicy":{"maxAttempts":4,"initialBackoff":"0.1s","maxBackoff":"1s",` +
		`"backoffMultiplier":2,"retryableStatusCodes":["UNAVAILABLE"]}}]}`
	pr := parseServiceConfig(scJSON, defaultMaxCallAttempts)
	if pr.Err != nil {
		b.Fatalf("parseServiceConfig: %v", pr.Err)
	}
	return resolver.State{
		Addresses:     addrs,
		ServiceConfig: pr,
	}
}

// BenchmarkAddChannelzTraceEventNoOp measures addChannelzTraceEvent when the
// resolver re-reports identical state (the common steady-state for polling
// resolvers). Pre-fix this marshals the whole state to indented JSON on every
// call even though nothing changed.
func BenchmarkAddChannelzTraceEventNoOp(b *testing.B) {
	state := benchResolverState(b)
	ccr := &ccResolverWrapper{
		cc:       &ClientConn{},
		curState: state, // same as the state we push => no meaningful change
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ccr.addChannelzTraceEvent(state)
	}
}

// BenchmarkAddChannelzTraceEventChange measures the case where the service
// config actually changes, to confirm the fix does not penalize real updates.
func BenchmarkAddChannelzTraceEventChange(b *testing.B) {
	state := benchResolverState(b)
	var empty serviceconfig.ParseResult
	ccr := &ccResolverWrapper{
		cc:       &ClientConn{},
		curState: resolver.State{ServiceConfig: &empty},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ccr.addChannelzTraceEvent(state)
	}
}
