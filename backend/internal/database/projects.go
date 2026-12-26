package database

import (
	"database/sql"
	"fmt"
	"strings"
)

// Run before serving traffic, with older writers stopped. The last atomic ALTER
// removes the legacy marker only after all copies have been verified.
func splitProjects(db *sql.DB) error {
	var added bool
	if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='contents' AND column_name='project_type')").Scan(&added); err != nil {
		return err
	}
	if !added {
		if _, err := db.Exec(`ALTER TABLE contents ADD project_type ENUM('software','video') NULL,
 ADD INDEX idx_project_list (kind,status,project_type,sort_order,published_at DESC,id DESC)`); err != nil {
			return err
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("UPDATE contents SET project_type='software',updated_at=updated_at WHERE kind='project' AND project_type IS NULL"); err != nil {
		return err
	}

	// Keep even unexpected historical values on non-project rows. Empty JSON
	// arrays, null and empty overrides carry no project data.
	const hasRepo = `c.repo_id IS NOT NULL OR c.repo_updated_at IS NOT NULL OR c.repo_sync_paused OR
 OCTET_LENGTH(CONCAT(c.repo_full_name,c.repo_name,c.repo_description,c.repo_language,c.repo_url))>0 OR
 (c.repo_overrides IS NOT NULL AND JSON_LENGTH(c.repo_overrides)>0 AND JSON_TYPE(c.repo_overrides)<>'NULL')`
	const hasSoftware = `c.kind='project' OR JSON_TYPE(c.tech_stack) NOT IN ('NULL','ARRAY') OR
 (JSON_TYPE(c.tech_stack)='ARRAY' AND JSON_LENGTH(c.tech_stack)>0) OR
 OCTET_LENGTH(CONCAT(c.demo_url,c.docs_url,c.release_url))>0 OR ` + hasRepo
	var drops []string
	for _, group := range []struct{ table, fields, where string }{
		{"project_software", "tech_stack,demo_url,docs_url,release_url", hasSoftware},
		{"project_github", "repo_id,repo_full_name,repo_name,repo_description,repo_language,repo_url,repo_updated_at,repo_overrides,repo_sync_paused", hasRepo},
	} {
		var src, checks []string
		for _, field := range strings.Split(group.fields, ",") {
			src = append(src, "c."+field)
			checks = append(checks, "(CAST(c."+field+" AS BINARY) <=> CAST(p."+field+" AS BINARY))")
			drops = append(drops, "DROP COLUMN "+field)
		}
		from := " FROM contents c LEFT JOIN " + group.table + " p ON p.content_id=c.id WHERE (" + group.where + ") AND "
		if _, err = tx.Exec("INSERT INTO " + group.table + " (content_id," + group.fields + ") SELECT c.id," + strings.Join(src, ",") + from + "p.content_id IS NULL"); err != nil {
			return err
		}
		var mismatches int
		if err = tx.QueryRow("SELECT COUNT(*)" + from + "(p.content_id IS NULL OR NOT (" + strings.Join(checks, " AND ") + "))").Scan(&mismatches); err != nil {
			return err
		}
		if mismatches != 0 {
			return fmt.Errorf("%s 迁移核对失败，%d 条不匹配，保留旧列", group.table, mismatches)
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec("ALTER TABLE contents " + strings.Join(drops, ","))
	return err
}
