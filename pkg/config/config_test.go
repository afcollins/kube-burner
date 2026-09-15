// Copyright 2026 The Kube-burner Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"strings"
	"testing"
	"time"
)

const incrementalTestConfig = `
jobs:
  - name: setup
    namespace: setup
    jobIterations: 1
  - name: rds
    namespace: rds
    jobIterations: 0
`

func TestParseWithUserdataIncrementalLoadProvidesIterations(t *testing.T) {
	setVars, err := ParseSetValues([]string{
		"jobs.1.incrementalLoad.pattern.type=linear",
		"jobs.1.incrementalLoad.pattern.linear.stepSize=9",
		"jobs.1.incrementalLoad.startIterations=18",
		"jobs.1.incrementalLoad.totalIterations=36",
	})
	if err != nil {
		t.Fatalf("parsing set values: %v", err)
	}

	spec, err := ParseWithUserdata("test-uuid", time.Hour, strings.NewReader(incrementalTestConfig), nil, false, nil, setVars)
	if err != nil {
		t.Fatalf("parsing incremental config: %v", err)
	}

	job := spec.Jobs[1]
	if job.JobIterations != 0 {
		t.Errorf("expected jobIterations to remain 0, got %d", job.JobIterations)
	}
	if job.IncrementalLoad == nil {
		t.Fatal("expected incrementalLoad to be configured")
	}
	if job.IncrementalLoad.StartIterations != 18 || job.IncrementalLoad.TotalIterations != 36 {
		t.Errorf("expected incremental iterations 18 through 36, got %d through %d", job.IncrementalLoad.StartIterations, job.IncrementalLoad.TotalIterations)
	}
	if job.IncrementalLoad.Pattern.Type != LinearPattern || job.IncrementalLoad.Pattern.Linear == nil || job.IncrementalLoad.Pattern.Linear.StepSize != 9 {
		t.Errorf("expected linear incremental step size 9, got %#v", job.IncrementalLoad.Pattern)
	}
}

func TestParseWithUserdataRejectsJobWithoutIterationSource(t *testing.T) {
	_, err := ParseWithUserdata("test-uuid", time.Hour, strings.NewReader(incrementalTestConfig), nil, false, nil, nil)
	if err == nil {
		t.Fatal("expected config without an iteration source to be rejected")
	}
	if !strings.Contains(err.Error(), "job rds has < 1 iterations") {
		t.Errorf("expected job iteration error, got %v", err)
	}
}
