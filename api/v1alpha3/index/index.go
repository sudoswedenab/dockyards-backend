// Copyright 2024 Sudo Sweden AB
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package index

import (
	"context"

	dockyardsv1 "github.com/sudoswedenab/dockyards-backend/api/v1alpha3"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	EmailField                     = ".spec.email"
	MemberReferencesField          = ".spec.memberRefs.name"
	OwnerReferencesField           = ".metadata.ownerReferences"
	SecretTypeField                = ".type"
	UIDField                       = ".metadata.uid"
	CredentialReferenceField       = ".spec.credentialRef"
	CodeField                      = ".spec.code"
	WorkloadTemplateReferenceField = ".spec.workloadTemplateRef"
	SelectorField                  = ".spec.selector"
	ProviderIDField                = ".spec.providerID"
)

func ByMemberReferences(ctx context.Context, mgr ctrl.Manager) error {
	err := mgr.GetFieldIndexer().IndexField(ctx, &dockyardsv1.Organization{},
		MemberReferencesField,
		byMemberReferences,
	)
	if err != nil {
		return err
	}

	return nil
}

func ByProviderID(obj client.Object) []string {
	user, ok := obj.(*dockyardsv1.User)
	if !ok {
		return nil
	}

	return []string{user.Spec.ProviderID}
}

func byMemberReferences(obj client.Object) []string {
	organization, ok := obj.(*dockyardsv1.Organization)
	if !ok {
		return nil
	}

	memberNames := make([]string, len(organization.Spec.MemberRefs)) //nolint:staticcheck
	for i, memberRef := range organization.Spec.MemberRefs {         //nolint:staticcheck
		memberNames[i] = memberRef.Name
	}

	return memberNames
}

func ByOwnerReferences(obj client.Object) []string {
	ownerReferences := obj.GetOwnerReferences()

	ownerUIDs := make([]string, len(ownerReferences))
	for i, ownerReference := range ownerReferences {
		ownerUIDs[i] = string(ownerReference.UID)
	}

	return ownerUIDs
}

func ByUID(ctx context.Context, mgr ctrl.Manager) error {
	objects := []client.Object{
		&dockyardsv1.Cluster{},
		&dockyardsv1.Node{},
		&dockyardsv1.NodePool{},
		&dockyardsv1.Organization{},
		&dockyardsv1.User{},
		&dockyardsv1.Workload{},
	}

	for _, object := range objects {
		err := mgr.GetFieldIndexer().IndexField(ctx, object, UIDField, byUID)
		if err != nil {
			return err
		}
	}

	return nil
}

func byUID(obj client.Object) []string {
	return []string{string(obj.GetUID())}
}

func ByEmail(ctx context.Context, mgr ctrl.Manager) error {
	err := mgr.GetFieldIndexer().IndexField(ctx, &dockyardsv1.User{},
		EmailField,
		byEmail,
	)
	if err != nil {
		return err
	}

	err = mgr.GetFieldIndexer().IndexField(ctx, &dockyardsv1.Invitation{},
		EmailField,
		byEmail,
	)
	if err != nil {
		return err
	}

	return nil
}

func byEmail(obj client.Object) []string {
	switch t := obj.(type) {
	case *dockyardsv1.User:
		return []string{t.Spec.Email}
	case *dockyardsv1.Invitation:
		return []string{t.Spec.Email}
	}

	return nil
}

func BySecretType(obj client.Object) []string {
	secret := obj.(*corev1.Secret)

	return []string{
		string(secret.Type),
	}
}

func TypedObjectRef(ref *corev1.TypedObjectReference) string {
	if ref.Namespace == nil {
		return ref.Kind + ref.Name
	}

	return *ref.Namespace + ref.Kind + ref.Name
}

func ByCredentialRef(obj client.Object) []string {
	organization, ok := obj.(*dockyardsv1.Organization)
	if !ok {
		return nil
	}

	if organization.Spec.CredentialRef == nil {
		return nil
	}

	return []string{TypedObjectRef(organization.Spec.CredentialRef)}
}

func byCode(obj client.Object) []string {
	switch t := obj.(type) {
	case *dockyardsv1.OrganizationVoucher:
		return []string{t.Spec.Code}
	case *dockyardsv1.VerificationRequest:
		return []string{t.Spec.Code}
	}

	return nil
}

func ByCode(ctx context.Context, mgr ctrl.Manager) error {
	err := mgr.GetFieldIndexer().IndexField(ctx, &dockyardsv1.OrganizationVoucher{},
		CodeField,
		byCode,
	)
	if err != nil {
		return err
	}

	err = mgr.GetFieldIndexer().IndexField(ctx, &dockyardsv1.VerificationRequest{},
		CodeField,
		byCode,
	)
	if err != nil {
		return err
	}

	return nil
}

func ByWorkloadTemplateReference(obj client.Object) []string {
	workload, ok := obj.(*dockyardsv1.Workload)
	if !ok {
		return nil
	}

	if workload.Spec.WorkloadTemplateRef == nil {
		return nil
	}

	return []string{TypedObjectRef(workload.Spec.WorkloadTemplateRef)}
}

func BySelector(ctx context.Context, mgr ctrl.Manager) error {
	err := mgr.GetFieldIndexer().IndexField(ctx, &dockyardsv1.WorkloadInventory{},
		SelectorField,
		bySelector,
	)
	if err != nil {
		return err
	}

	return nil
}

func MatchLabelsSummary(labels map[string]string) string {
	var s string
	for k, v := range labels {
		s = s + k + v
	}

	return s
}

func bySelector(obj client.Object) []string {
	workloadInventory, ok := obj.(*dockyardsv1.WorkloadInventory)
	if !ok {
		return nil
	}

	return []string{MatchLabelsSummary(workloadInventory.Spec.Selector.MatchLabels)}
}
