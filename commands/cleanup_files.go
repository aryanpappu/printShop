package commands

import (
	"context"
	"errors"
	"io/fs"

	"go.laravel.com/storage"

	"app/models"
)

// deleteStored deletes every file kept for an upload: the file the customer
// sent and, for a Word or PowerPoint file, the PDF it was converted to. A
// file that's already gone counts as deleted.
func deleteStored(ctx context.Context, disk *storage.Disk, upload models.Upload) error {
	var errs []error
	for _, path := range upload.StoredPaths() {
		if err := disk.Delete(ctx, path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
