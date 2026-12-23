// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"os"
	"testing"

	"github.com/highfivelabs/krm-rest-runtime/crdcheck"
	"k8s.io/apiextensions-apiserver/pkg/apis/apiextensions"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	structuralschema "k8s.io/apiextensions-apiserver/pkg/apiserver/schema"
	"k8s.io/apiextensions-apiserver/pkg/apiserver/schema/pruning"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// A form's questions are a JSON schema: the API server must keep a keyword
// the kind does not know, or the form is published without it.
func TestFormKeepsSchemaKeywords(t *testing.T) {
	crds, err := crdcheck.Load(os.DirFS("config/crds"))
	if err != nil {
		t.Fatal(err)
	}
	s := crdcheck.Schema(crds["Form.form.datadog.hfl.dev"], "v1alpha1")
	if s == nil {
		t.Fatal("no Form CRD")
	}
	internal := &apiextensions.JSONSchemaProps{}
	if err := apiextensionsv1.Convert_v1_JSONSchemaProps_To_apiextensions_JSONSchemaProps(s, internal, nil); err != nil {
		t.Fatal(err)
	}
	structural, err := structuralschema.NewStructural(internal)
	if err != nil {
		t.Fatal(err)
	}
	obj := map[string]any{"spec": map[string]any{"version": map[string]any{"data_definition": map[string]any{
		"type": "object", "allOf": []any{map[string]any{"if": map[string]any{}}},
	}}}}
	pruning.Prune(obj, structural, true)
	if _, ok, _ := unstructured.NestedSlice(obj, "spec", "version", "data_definition", "allOf"); !ok {
		t.Errorf("allOf was dropped: %v", obj["spec"])
	}
}
