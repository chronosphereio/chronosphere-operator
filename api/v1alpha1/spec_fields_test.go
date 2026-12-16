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
	"reflect"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
)

// See hack/swagger-transform.jq for why spec fields need omitempty.
func TestSpecFieldsAreOptional(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	seen := map[reflect.Type]bool{}
	var walk func(typ reflect.Type, path string)
	walk = func(typ reflect.Type, path string) {
		for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Map {
			typ = typ.Elem()
		}
		if typ.Kind() != reflect.Struct || seen[typ] {
			return
		}
		seen[typ] = true
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			tag := field.Tag.Get("json")
			if tag == "" || tag == "-" {
				continue
			}
			if !strings.Contains(tag, ",omitempty") {
				t.Errorf("%s.%s: json tag %q lacks omitempty", path, field.Name, tag)
			}
			walk(field.Type, path+"."+field.Name)
		}
	}
	specs := 0
	for _, typ := range scheme.KnownTypes(GroupVersion) {
		if spec, ok := typ.FieldByName("Spec"); ok {
			specs++
			walk(spec.Type, typ.Name()+".Spec")
		}
	}
	if specs == 0 {
		t.Fatal("no spec types registered")
	}
}
