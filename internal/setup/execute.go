package setup

import (
	"fmt"
	"os"
	"path/filepath"
)

// ExecutePlan applies a SetupPlan to disk unless dryRun is true.
func ExecutePlan(plan *SetupPlan, dryRun bool) (*ExecutionResult, error) {
	if plan == nil {
		return nil, fmt.Errorf("setup plan is nil")
	}
	res := &ExecutionResult{
		DryRun: dryRun,
		Items:  make([]ExecutedItem, 0, len(plan.Items)),
	}

	stamp := plan.GeneratedAt.Format("20060102-150405")

	for _, item := range plan.Items {
		execItem := ExecutedItem{Planned: item}
		if item.Action == ActionSkip {
			res.Skipped++
			res.Items = append(res.Items, execItem)
			continue
		}
		if dryRun {
			execItem.Applied = false
			res.Succeeded++
			res.Items = append(res.Items, execItem)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(item.DestPath), 0o755); err != nil {
			execItem.Err = fmt.Errorf("mkdir %s: %w", filepath.Dir(item.DestPath), err)
			res.Failed++
			res.Items = append(res.Items, execItem)
			continue
		}

		if item.Action == ActionBackupOverwrite || (item.Action == ActionAppend && item.ExistingExists) {
			if existing, err := os.ReadFile(item.DestPath); err == nil {
				backupPath := fmt.Sprintf("%s.bak.%s", item.DestPath, stamp)
				if writeErr := os.WriteFile(backupPath, existing, 0o644); writeErr != nil {
					execItem.Err = fmt.Errorf("backup %s: %w", backupPath, writeErr)
					res.Failed++
					res.Items = append(res.Items, execItem)
					continue
				}
				execItem.BackupPath = backupPath
			}
		}

		if err := os.WriteFile(item.DestPath, []byte(item.Content), 0o644); err != nil {
			execItem.Err = fmt.Errorf("write %s: %w", item.DestPath, err)
			res.Failed++
			res.Items = append(res.Items, execItem)
			continue
		}

		execItem.Applied = true
		res.Succeeded++
		res.Items = append(res.Items, execItem)
	}

	return res, nil
}
