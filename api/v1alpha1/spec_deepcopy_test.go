/*
Copyright 2024.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"

	"chronosphere.io/chronosphere-operator/models"
)

// Every sample, and its spec, is deep copied, then every string reachable from
// the copy is overwritten: the original must not change.
func TestDeepCopySharesNothingWithOriginal(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	decoder := serializer.NewCodecFactory(scheme).UniversalDeserializer()

	samples, err := filepath.Glob("../../config/samples/monitoring_*.yaml")
	if err != nil || len(samples) == 0 {
		t.Fatalf("no samples found: %v", err)
	}
	for _, path := range samples {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			orig, _, err := decoder.Decode(data, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			before, _ := json.Marshal(orig)

			copied := orig.DeepCopyObject()
			if !equality.Semantic.DeepEqual(copied, orig) {
				t.Fatalf("copy differs from original:\n%+v\n%+v", copied, orig)
			}
			overwriteStrings(reflect.ValueOf(copied))
			if overwritten, _ := json.Marshal(copied); string(overwritten) == string(before) {
				t.Fatal("overwriting the copy's strings changed nothing")
			}
			if after, _ := json.Marshal(orig); string(after) != string(before) {
				t.Fatalf("editing the copy changed the original:\nbefore %s\nafter  %s", before, after)
			}

			spec := reflect.ValueOf(orig).Elem().FieldByName("Spec").Addr()
			overwriteStrings(spec.MethodByName("DeepCopy").Call(nil)[0])
			if after, _ := json.Marshal(orig); string(after) != string(before) {
				t.Fatal("editing the spec's DeepCopy changed the original")
			}
			if !reflect.Zero(spec.Type()).MethodByName("DeepCopy").Call(nil)[0].IsNil() {
				t.Fatal("DeepCopy of a nil spec is not nil")
			}
		})
	}
}

// A spec JSON cannot encode must not copy as an empty spec.
func TestDeepCopyPanicsOnUnencodableSpec(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("DeepCopy of a spec holding NaN returned instead of panicking")
		}
	}()
	spec := &ChronosphereDropRuleSpec{ValueBasedDrop: &models.DropRuleValueBasedDrop{TargetDropValue: math.NaN()}}
	spec.DeepCopy()
}

func overwriteStrings(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			overwriteStrings(v.Elem())
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Field(i).CanSet() {
				overwriteStrings(v.Field(i))
			}
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			overwriteStrings(v.Index(i))
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			e := reflect.New(v.Type().Elem()).Elem()
			e.Set(v.MapIndex(k))
			overwriteStrings(e)
			v.SetMapIndex(k, e)
		}
	case reflect.String:
		if v.CanSet() {
			v.SetString("overwritten")
		}
	}
}
