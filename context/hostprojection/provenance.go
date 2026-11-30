package hostprojection

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	// CodeProvenanceMissing means the host did not supply verifiable
	// provenance facts for a model-visible entry.
	CodeProvenanceMissing Code = "host_context.provenance_missing"
	// CodeProvenanceMalformed means provenance facts are structurally invalid.
	CodeProvenanceMalformed Code = "host_context.provenance_malformed"
	// CodeProvenanceMismatch means provenance facts disagree with the admitted
	// descriptor or with the resolved entry itself.
	CodeProvenanceMismatch Code = "host_context.provenance_mismatch"
)

// EntryProvenance is the minimal verifiable identity of one model-visible
// entry. It never carries a source body: Reference and Digest are the admitted
// descriptor facts, Length is the resolved byte length.
type EntryProvenance struct {
	Reference string `json:"reference"`
	Digest    string `json:"digest"`
	Length    int    `json:"length"`
}

// ProvenanceResolver is a Resolver that can also report verifiable provenance
// for each resolved entry. Digests are identity evidence, not authorization.
type ProvenanceResolver interface {
	Resolver
	Provenance(reference SourceReference, material Material) (EntryProvenance, error)
}

// ResolveWithProvenance admits the descriptor, resolves every currently
// authorized source, and enforces one verifiable provenance record per
// model-visible entry before returning any material.
func ResolveWithProvenance(ctx context.Context, descriptor Descriptor, resolver ProvenanceResolver) (Snapshot, Resolution, []EntryProvenance, error) {
	snapshot, err := Admit(descriptor)
	if err != nil {
		return Snapshot{}, Resolution{}, nil, err
	}
	return resolveAdmittedWithProvenance(ctx, snapshot, resolver)
}

// ResolveBoundWithProvenance combines native continuation binding with the
// provenance invariant.
func ResolveBoundWithProvenance(ctx context.Context, descriptor Descriptor, expected SourceBinding, resolver ProvenanceResolver) (Snapshot, Resolution, []EntryProvenance, error) {
	snapshot, err := Admit(descriptor)
	if err != nil {
		return Snapshot{}, Resolution{}, nil, err
	}
	if err := RequireBinding(snapshot, expected); err != nil {
		return Snapshot{}, Resolution{}, nil, err
	}
	return resolveAdmittedWithProvenance(ctx, snapshot, resolver)
}

func resolveAdmittedWithProvenance(ctx context.Context, snapshot Snapshot, resolver ProvenanceResolver) (Snapshot, Resolution, []EntryProvenance, error) {
	if resolver == nil {
		return Snapshot{}, Resolution{}, nil, fail(CodeResolverDenied, "resolver")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	refs := snapshot.Descriptor().SourceReferences
	materials := make([]Material, 0, len(refs))
	provenance := make([]EntryProvenance, 0, len(refs))
	totalBytes := 0
	for _, reference := range refs {
		material, resolveErr := resolver.ResolveHostContext(ctx, reference)
		if resolveErr != nil {
			if errors.Is(resolveErr, ErrSourceNotFound) {
				return Snapshot{}, Resolution{}, nil, fail(CodeSourceNotFound, "source_references")
			}
			return Snapshot{}, Resolution{}, nil, fail(CodeResolverDenied, "source_references")
		}
		role := strings.TrimSpace(material.Role)
		materialBytes := len(role) + len(material.Content)
		if !utf8.ValidString(material.Role) || !utf8.ValidString(material.Content) || role == "" || strings.TrimSpace(material.Content) == "" || len(material.Role) > maxMaterialRoleBytes || len(material.Content) > maxMaterialContentBytes || materialBytes > maxResolvedMaterialBytes-totalBytes {
			return Snapshot{}, Resolution{}, nil, fail(CodeLimitExceeded, "materials.bytes")
		}
		entry, provErr := resolver.Provenance(reference, material)
		if provErr != nil {
			return Snapshot{}, Resolution{}, nil, fail(CodeProvenanceMissing, "provenance")
		}
		if err := validateProvenance(reference, Material{Role: role, Content: material.Content}, entry, DefaultLimits()); err != nil {
			return Snapshot{}, Resolution{}, nil, err
		}
		totalBytes += materialBytes
		materials = append(materials, Material{Role: role, Content: material.Content})
		provenance = append(provenance, entry)
	}
	return snapshot, Resolution{materials: materials}, provenance, nil
}

func validateProvenance(reference SourceReference, material Material, entry EntryProvenance, limits Limits) error {
	entry.Reference = strings.TrimSpace(entry.Reference)
	entry.Digest = strings.TrimSpace(entry.Digest)
	if entry.Reference == "" || entry.Digest == "" || entry.Length <= 0 {
		return fail(CodeProvenanceMissing, "provenance")
	}
	if len(entry.Reference) > limits.MaxReferenceBytes || len(entry.Digest) > limits.MaxDigestBytes {
		return fail(CodeProvenanceMalformed, "provenance")
	}
	if entry.Reference != reference.Reference || entry.Digest != reference.Digest {
		return fail(CodeProvenanceMismatch, "provenance.identity")
	}
	if entry.Length != len(material.Role)+len(material.Content) {
		return fail(CodeProvenanceMismatch, "provenance.length")
	}
	return nil
}
