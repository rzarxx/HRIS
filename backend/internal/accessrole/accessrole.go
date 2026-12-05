// Package accessrole mengelola role akses buatan super admin (D81): kumpulan toggle dari permission.Catalog
// yang diberikan ke akun admin web. Akses akun dibaca dari database setiap request, jadi perubahan toggle
// langsung berlaku tanpa keluar.
package accessrole

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rzarxx/HRIS/backend/internal/audit"
	"github.com/rzarxx/HRIS/backend/internal/permission"
	"github.com/rzarxx/HRIS/backend/internal/platform/database"
	"github.com/rzarxx/HRIS/backend/internal/platform/httpx"
	"github.com/rzarxx/HRIS/backend/internal/platform/pgconv"
	"github.com/rzarxx/HRIS/backend/internal/store"
)

const (
	maxName        = 60
	maxDescription = 300
)

type Service struct {
	pool *pgxpool.Pool
	q    *store.Queries
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool, q: store.New(pool)} }

// Role adalah satu role akses beserta toggle yang menyala.
type Role struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	IsFull       bool     `json:"is_full"`
	Permissions  []string `json:"permissions"`
	AccountCount int64    `json:"account_count"`
}

// Input adalah isian buat dan ubah role. Permissions nil pada PATCH berarti tidak diubah.
type Input struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions *[]string `json:"permissions"`
}

func errLocked(message string) error {
	return httpx.NewError(http.StatusConflict, "ROLE_LOCKED", message)
}

// List mengembalikan semua role, role penuh lebih dulu. Toggle role penuh ditampilkan sebagai seluruh katalog.
func (s *Service) List(ctx context.Context) ([]Role, error) {
	rows, err := s.q.ListAccessRoles(ctx)
	if err != nil {
		return nil, err
	}
	all := make([]string, len(permission.Catalog))
	for i, c := range permission.Catalog {
		all[i] = c.Key
	}
	out := make([]Role, len(rows))
	for i, r := range rows {
		perms := r.Permissions
		if r.IsFull {
			perms = all
		}
		out[i] = Role{ID: r.ID.String(), Name: r.Name, Description: r.Description, IsFull: r.IsFull, Permissions: perms, AccountCount: r.AccountCount}
	}
	return out, nil
}

func (s *Service) find(ctx context.Context, id uuid.UUID) (Role, error) {
	roles, err := s.List(ctx)
	if err != nil {
		return Role{}, err
	}
	for _, r := range roles {
		if r.ID == id.String() {
			return r, nil
		}
	}
	return Role{}, httpx.ErrNotFound()
}

// clean memeriksa nama, keterangan, dan toggle: key harus ada di katalog dan syaratnya ikut menyala.
func clean(ctx context.Context, q *store.Queries, id uuid.UUID, in Input) (Input, []string, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	fields := map[string]string{}
	switch {
	case in.Name == "":
		fields["name"] = "Nama role wajib diisi."
	case len([]rune(in.Name)) > maxName:
		fields["name"] = "Nama role paling banyak 60 karakter."
	default:
		taken, err := q.AccessRoleNameTaken(ctx, store.AccessRoleNameTakenParams{Name: in.Name, ID: id})
		if err != nil {
			return in, nil, err
		}
		if taken {
			fields["name"] = "Nama role sudah dipakai."
		}
	}
	if len([]rune(in.Description)) > maxDescription {
		fields["description"] = "Keterangan paling banyak 300 karakter."
	}
	var keys []string
	if in.Permissions != nil {
		for _, k := range *in.Permissions {
			if !permission.InCatalog(k) {
				fields["permissions"] = "Akses tidak dikenal: " + k + "."
				break
			}
			if !slices.Contains(keys, k) {
				keys = append(keys, k)
			}
		}
		if _, bad := fields["permissions"]; !bad {
			if missing := permission.MissingRequirements(keys); len(missing) > 0 {
				fields["permissions"] = "Akses berikut wajib ikut dinyalakan: " + strings.Join(missing, ", ") + "."
			}
		}
		slices.Sort(keys)
	}
	if len(fields) > 0 {
		return in, nil, httpx.Validation(fields)
	}
	if keys == nil {
		keys = []string{}
	}
	return in, keys, nil
}

func setPermissions(ctx context.Context, q *store.Queries, id uuid.UUID, keys []string) error {
	if err := q.DeleteAccessRolePermissions(ctx, id); err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	return q.InsertAccessRolePermissions(ctx, store.InsertAccessRolePermissionsParams{RoleID: id, PermissionKeys: keys})
}

// Create membuat role baru dengan toggle yang dipilih.
func (s *Service) Create(ctx context.Context, actor audit.Entry, in Input) (Role, error) {
	var id uuid.UUID
	err := database.InTx(ctx, s.pool, func(q *store.Queries) error {
		cleaned, keys, err := clean(ctx, q, uuid.Nil, in)
		if err != nil {
			return err
		}
		if id, err = q.InsertAccessRole(ctx, store.InsertAccessRoleParams{Name: cleaned.Name, Description: cleaned.Description}); err != nil {
			return err
		}
		if err := setPermissions(ctx, q, id, keys); err != nil {
			return err
		}
		actor.Action, actor.Entity, actor.EntityID = audit.AccessRoleCreated, "access_role", id
		actor.Detail = map[string]any{"name": cleaned.Name, "permissions": keys}
		return audit.Write(ctx, q, actor)
	})
	if err != nil {
		return Role{}, err
	}
	return s.find(ctx, id)
}

// Update mengganti nama, keterangan, dan toggle. Toggle role penuh tidak bisa diubah.
func (s *Service) Update(ctx context.Context, actor audit.Entry, id uuid.UUID, in Input) (Role, error) {
	err := database.InTx(ctx, s.pool, func(q *store.Queries) error {
		role, err := q.LockAccessRole(ctx, id)
		if pgconv.IsNoRows(err) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		if role.IsFull && in.Permissions != nil {
			return errLocked("Role penuh selalu memegang semua akses; hanya nama dan keterangannya yang bisa diubah.")
		}
		cleaned, keys, err := clean(ctx, q, id, in)
		if err != nil {
			return err
		}
		detail := map[string]any{}
		if cleaned.Name != role.Name {
			detail["name"] = map[string]string{"from": role.Name, "to": cleaned.Name}
		}
		if cleaned.Description != role.Description {
			detail["description_changed"] = true
		}
		if err := q.UpdateAccessRole(ctx, store.UpdateAccessRoleParams{ID: id, Name: cleaned.Name, Description: cleaned.Description}); err != nil {
			return err
		}
		if in.Permissions != nil {
			before, err := q.AccessRolePermissions(ctx, id)
			if err != nil {
				return err
			}
			added, removed := diff(before, keys)
			if len(added) > 0 || len(removed) > 0 {
				if err := setPermissions(ctx, q, id, keys); err != nil {
					return err
				}
				detail["added"], detail["removed"] = added, removed
			}
		}
		if len(detail) == 0 {
			return nil
		}
		actor.Action, actor.Entity, actor.EntityID = audit.AccessRoleUpdated, "access_role", id
		actor.Detail = detail
		return audit.Write(ctx, q, actor)
	})
	if err != nil {
		return Role{}, err
	}
	return s.find(ctx, id)
}

func diff(before, after []string) (added, removed []string) {
	added, removed = []string{}, []string{}
	for _, k := range after {
		if !slices.Contains(before, k) {
			added = append(added, k)
		}
	}
	for _, k := range before {
		if !slices.Contains(after, k) {
			removed = append(removed, k)
		}
	}
	return added, removed
}

// Delete menghapus role yang tidak dipakai akun mana pun. Role penuh tidak bisa dihapus.
func (s *Service) Delete(ctx context.Context, actor audit.Entry, id uuid.UUID) error {
	return database.InTx(ctx, s.pool, func(q *store.Queries) error {
		role, err := q.LockAccessRole(ctx, id)
		if pgconv.IsNoRows(err) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		if role.IsFull {
			return errLocked("Role penuh tidak bisa dihapus.")
		}
		used, err := q.AccessRoleInUse(ctx, id)
		if err != nil {
			return err
		}
		if used {
			return httpx.NewError(http.StatusConflict, "ROLE_IN_USE", "Role masih dipakai akun. Ganti dulu role akun-akun itu.")
		}
		if err := q.DeleteAccessRole(ctx, id); err != nil {
			return err
		}
		actor.Action, actor.Entity, actor.EntityID = audit.AccessRoleDeleted, "access_role", id
		actor.Detail = map[string]any{"name": role.Name}
		return audit.Write(ctx, q, actor)
	})
}
