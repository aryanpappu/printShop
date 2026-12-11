// Package files names the disk that keeps customers' uploads, converted
// PDFs, generated previews and shops' payment QR images.
//
// It is the disk FILESYSTEM_DISK names: "local" (storage/app/private) by
// default, or "s3" for Amazon S3 or an S3-compatible service such as
// Cloudflare R2 or MinIO, configured with the AWS_* variables (see
// .env.example). The app only ever streams files through the disk, so the
// same code works on both.
package files

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/storage"
)

// Disk is the configured disk for stored files. It resolves the disk from
// ctx on each call, so it can be made once and used with any context the
// app carries (a request, a job or a command).
func Disk(ctx context.Context) *storage.Disk {
	name := config.From(ctx).Filesystems.Default
	if name == "" {
		name = "local"
	}

	return storage.Use(name)
}
