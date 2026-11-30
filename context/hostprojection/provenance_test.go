package hostprojection

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type provenanceResolver struct {
	countingResolver
	entry         EntryProvenance
	provenanceErr error
}

func (r *provenanceResolver) Provenance(_ SourceReference, _ Material) (EntryProvenance, error) {
	if r.provenanceErr != nil {
		return EntryProvenance{}, r.provenanceErr
	}
	return r.entry, nil
}

func provenanceFor(descriptor Descriptor, material Material) EntryProvenance {
	reference := descriptor.SourceReferences[0]
	return EntryProvenance{
		Reference: reference.Reference,
		Digest:    reference.Digest,
		Length:    len(strings.TrimSpace(material.Role)) + len(material.Content),
	}
}

func TestResolveWithProvenanceAcceptsMatchingFacts(t *testing.T) {
	descriptor := validDescriptor(t)
	material := Material{Role: "system", Content: "current authorized context"}
	resolver := &provenanceResolver{countingResolver: countingResolver{material: material}}
	resolver.entry = provenanceFor(descriptor, material)

	snapshot, resolution, records, err := ResolveWithProvenance(context.Background(), descriptor, resolver)
	if err != nil {
		t.Fatalf("ResolveWithProvenance() error = %v", err)
	}
	if snapshot.Descriptor().ProjectionID != descriptor.ProjectionID {
		t.Fatalf("snapshot identity = %q", snapshot.Descriptor().ProjectionID)
	}
	if len(records) != 1 || records[0] != resolver.entry {
		t.Fatalf("records = %#v, want the admitted provenance", records)
	}
	if materials := resolution.Materials(); len(materials) != 1 || materials[0] != material {
		t.Fatalf("materials = %#v, want resolved material", materials)
	}
}

func TestResolveWithProvenanceFailsClosedWhenFactsMissing(t *testing.T) {
	descriptor := validDescriptor(t)
	resolver := &provenanceResolver{
		countingResolver: countingResolver{material: Material{Role: "system", Content: "body"}},
		provenanceErr:    errors.New("provenance unavailable"),
	}
	_, resolution, records, err := ResolveWithProvenance(context.Background(), descriptor, resolver)
	if err == nil || errorCode(t, err) != CodeProvenanceMissing {
		t.Fatalf("error = %v, want %s", err, CodeProvenanceMissing)
	}
	if len(records) != 0 || len(resolution.Materials()) != 0 {
		t.Fatalf("records=%#v materials=%#v, want no partial output", records, resolution.Materials())
	}
}

func TestResolveWithProvenanceRejectsIdentityMismatch(t *testing.T) {
	descriptor := validDescriptor(t)
	material := Material{Role: "system", Content: "body"}
	resolver := &provenanceResolver{countingResolver: countingResolver{material: material}}
	resolver.entry = provenanceFor(descriptor, material)
	resolver.entry.Digest = "source-digest-other"

	_, _, _, err := ResolveWithProvenance(context.Background(), descriptor, resolver)
	if err == nil || errorCode(t, err) != CodeProvenanceMismatch {
		t.Fatalf("error = %v, want %s", err, CodeProvenanceMismatch)
	}
}

func TestResolveWithProvenanceRejectsLengthMismatch(t *testing.T) {
	descriptor := validDescriptor(t)
	material := Material{Role: "system", Content: "body"}
	resolver := &provenanceResolver{countingResolver: countingResolver{material: material}}
	resolver.entry = provenanceFor(descriptor, material)
	resolver.entry.Length++

	_, _, _, err := ResolveWithProvenance(context.Background(), descriptor, resolver)
	if err == nil || errorCode(t, err) != CodeProvenanceMismatch {
		t.Fatalf("error = %v, want %s", err, CodeProvenanceMismatch)
	}
}

func TestResolveWithProvenanceRejectsMalformedFacts(t *testing.T) {
	descriptor := validDescriptor(t)
	material := Material{Role: "system", Content: "body"}
	resolver := &provenanceResolver{countingResolver: countingResolver{material: material}}
	resolver.entry = provenanceFor(descriptor, material)
	resolver.entry.Reference = strings.Repeat("r", DefaultLimits().MaxReferenceBytes+1)

	_, _, _, err := ResolveWithProvenance(context.Background(), descriptor, resolver)
	if err == nil || errorCode(t, err) != CodeProvenanceMalformed {
		t.Fatalf("error = %v, want %s", err, CodeProvenanceMalformed)
	}
}

func TestResolveBoundWithProvenanceRequiresBinding(t *testing.T) {
	descriptor := validDescriptor(t)
	material := Material{Role: "system", Content: "body"}
	resolver := &provenanceResolver{countingResolver: countingResolver{material: material}}
	resolver.entry = provenanceFor(descriptor, material)

	_, _, _, err := ResolveBoundWithProvenance(context.Background(), descriptor, SourceBinding{}, resolver)
	if err == nil || errorCode(t, err) != CodeSourceBindingRequired {
		t.Fatalf("error = %v, want %s", err, CodeSourceBindingRequired)
	}
	if resolver.calls != 0 {
		t.Fatalf("resolver calls = %d, want 0 before binding verification", resolver.calls)
	}
}
