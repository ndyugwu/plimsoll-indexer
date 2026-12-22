package store

import (
	"context"
	"testing"
)

func TestEncryptedReporterMetadata(t *testing.T) {
	db := newDatabase(t)
	ctx := context.Background()

	_, err := db.pool.Exec(ctx, `INSERT INTO reporters (address, role, name) VALUES ('GABC123', 1, 'Test')`)
	if err != nil {
		t.Fatalf("insert test reporter: %v", err)
	}

	secretPayload := []byte("encrypted-sensitive-data")
	err = db.UpdateReporterMetadataEncrypted(ctx, "GABC123", secretPayload)
	if err != nil {
		t.Fatalf("UpdateReporterMetadataEncrypted: %v", err)
	}

	got, err := db.GetReporterEncryptedMetadata(ctx, "GABC123")
	if err != nil {
		t.Fatalf("GetReporterEncryptedMetadata: %v", err)
	}

	if string(got) != string(secretPayload) {
		t.Errorf("got %q, want %q", got, secretPayload)
	}
}
