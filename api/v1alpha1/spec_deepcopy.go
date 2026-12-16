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

import "encoding/json"

// The spec types are go-swagger models, which have no deep copy methods for
// controller-gen to call, so they are copied through their JSON form. The copy
// decodes into a fresh value because out may still share maps and pointers
// with in.
func deepCopyJSON[T any](in, out *T) {
	b, err := json.Marshal(in)
	if err != nil {
		panic(err)
	}
	var copied T
	if err := json.Unmarshal(b, &copied); err != nil {
		panic(err)
	}
	*out = copied
}

func (in *ChronosphereClassicDashboardSpec) DeepCopyInto(out *ChronosphereClassicDashboardSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereClassicDashboardSpec) DeepCopy() *ChronosphereClassicDashboardSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereClassicDashboardSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereCollectionSpec) DeepCopyInto(out *ChronosphereCollectionSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereCollectionSpec) DeepCopy() *ChronosphereCollectionSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereCollectionSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereDashboardSpec) DeepCopyInto(out *ChronosphereDashboardSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereDashboardSpec) DeepCopy() *ChronosphereDashboardSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereDashboardSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereDropRuleSpec) DeepCopyInto(out *ChronosphereDropRuleSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereDropRuleSpec) DeepCopy() *ChronosphereDropRuleSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereDropRuleSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereMappingRuleSpec) DeepCopyInto(out *ChronosphereMappingRuleSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereMappingRuleSpec) DeepCopy() *ChronosphereMappingRuleSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereMappingRuleSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereMonitorSpec) DeepCopyInto(out *ChronosphereMonitorSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereMonitorSpec) DeepCopy() *ChronosphereMonitorSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereMonitorSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereNotificationPolicySpec) DeepCopyInto(out *ChronosphereNotificationPolicySpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereNotificationPolicySpec) DeepCopy() *ChronosphereNotificationPolicySpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereNotificationPolicySpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereNotifierSpec) DeepCopyInto(out *ChronosphereNotifierSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereNotifierSpec) DeepCopy() *ChronosphereNotifierSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereNotifierSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereRecordingRuleSpec) DeepCopyInto(out *ChronosphereRecordingRuleSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereRecordingRuleSpec) DeepCopy() *ChronosphereRecordingRuleSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereRecordingRuleSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereResourcePoolsSpec) DeepCopyInto(out *ChronosphereResourcePoolsSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereResourcePoolsSpec) DeepCopy() *ChronosphereResourcePoolsSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereResourcePoolsSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereRollupRuleSpec) DeepCopyInto(out *ChronosphereRollupRuleSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereRollupRuleSpec) DeepCopy() *ChronosphereRollupRuleSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereRollupRuleSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereSLOSpec) DeepCopyInto(out *ChronosphereSLOSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereSLOSpec) DeepCopy() *ChronosphereSLOSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereSLOSpec)
	in.DeepCopyInto(out)
	return out
}

func (in *ChronosphereTeamSpec) DeepCopyInto(out *ChronosphereTeamSpec) {
	deepCopyJSON(in, out)
}

func (in *ChronosphereTeamSpec) DeepCopy() *ChronosphereTeamSpec {
	if in == nil {
		return nil
	}
	out := new(ChronosphereTeamSpec)
	in.DeepCopyInto(out)
	return out
}
