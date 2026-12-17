package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// ResetTableCount 描述资源域重置中单张表的预期或实际删除行数。
type ResetTableCount struct {
	Table string
	Rows  int64
}

// ResetCounts 按固定顺序返回资源域重置涉及的逐表行数与合计。
type ResetCounts struct {
	Tables []ResetTableCount
	Total  int64
}

var resetResourceTableOrder = []string{
	"resource_log",
	"action_log",
	"ticket_log",
	"ticket",
	"release_sign_request",
	"release_task_run",
	"release_task",
	"diagnosis_connection_resource",
	"diagnosis_run",
	"resource",
}

const resetDeleteBatchSize = 500

type resourceResetPlan struct {
	counts            map[string]int64
	releaseTaskIDs    []int64
	releaseTaskRunIDs []int64
	releaseSignIDs    []int64
}

// ResetResourceDomain 在单个事务内预演或执行资源域数据重置。
// execute 为 false 时仅统计并回滚，不修改数据库。
func ResetResourceDomain(db *sql.DB, execute bool) (ResetCounts, error) {
	if db == nil {
		return ResetCounts{}, fmt.Errorf("数据库连接为空")
	}
	tx, err := db.Begin()
	if err != nil {
		return ResetCounts{}, fmt.Errorf("开启清理事务: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	plan, err := buildResourceResetPlan(tx)
	if err != nil {
		return ResetCounts{}, err
	}
	result := plan.result()
	if !execute {
		return result, nil
	}
	if err := executeResourceReset(tx, plan); err != nil {
		return ResetCounts{}, err
	}
	if err := tx.Commit(); err != nil {
		return ResetCounts{}, fmt.Errorf("提交清理事务: %w", err)
	}
	return result, nil
}

func (p *resourceResetPlan) result() ResetCounts {
	out := ResetCounts{Tables: make([]ResetTableCount, 0, len(resetResourceTableOrder))}
	for _, table := range resetResourceTableOrder {
		rows := p.counts[table]
		out.Tables = append(out.Tables, ResetTableCount{Table: table, Rows: rows})
		out.Total += rows
	}
	return out
}

func buildResourceResetPlan(tx *sql.Tx) (*resourceResetPlan, error) {
	plan := &resourceResetPlan{counts: make(map[string]int64, len(resetResourceTableOrder))}

	counts := []struct {
		table string
		where string
	}{
		{"resource_log", ""},
		{"action_log", ""},
		{"ticket", "resource_id IS NOT NULL"},
		{"ticket_log", "ticket_id IN (SELECT id FROM ticket WHERE resource_id IS NOT NULL)"},
		{"diagnosis_connection_resource", ""},
		{"diagnosis_run", "resource_id IS NOT NULL"},
		{"resource", ""},
	}
	for _, item := range counts {
		query := "SELECT COUNT(*) FROM " + item.table
		if item.where != "" {
			query += " WHERE " + item.where
		}
		var n int64
		if err := tx.QueryRow(query).Scan(&n); err != nil {
			return nil, fmt.Errorf("统计 %s: %w", item.table, err)
		}
		plan.counts[item.table] = n
	}

	taskIDs, err := selectReferencedReleaseTaskIDs(tx)
	if err != nil {
		return nil, err
	}
	plan.releaseTaskIDs = taskIDs
	plan.counts["release_task"] = int64(len(taskIDs))
	taskSet := make(map[int64]struct{}, len(taskIDs))
	for _, id := range taskIDs {
		taskSet[id] = struct{}{}
	}

	runIDs, err := selectReleaseTaskRunIDs(tx, taskSet)
	if err != nil {
		return nil, err
	}
	plan.releaseTaskRunIDs = runIDs
	plan.counts["release_task_run"] = int64(len(runIDs))
	runSet := make(map[int64]struct{}, len(runIDs))
	for _, id := range runIDs {
		runSet[id] = struct{}{}
	}

	signIDs, err := selectReleaseSignRequestIDs(tx, taskSet, runSet)
	if err != nil {
		return nil, err
	}
	plan.releaseSignIDs = signIDs
	plan.counts["release_sign_request"] = int64(len(signIDs))
	return plan, nil
}

func selectReferencedReleaseTaskIDs(tx *sql.Tx) ([]int64, error) {
	rows, err := tx.Query(`SELECT id, resource_id, resource_ids FROM release_task ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("读取 release_task: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id, resourceID int64
		var raw string
		if err := rows.Scan(&id, &resourceID, &raw); err != nil {
			return nil, fmt.Errorf("读取 release_task: %w", err)
		}
		if releaseTaskReferencesResource(resourceID, raw) {
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取 release_task: %w", err)
	}
	return ids, nil
}

func releaseTaskReferencesResource(resourceID int64, raw string) bool {
	if resourceID != 0 {
		return true
	}
	var ids []int64
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &ids); err != nil {
		return true
	}
	for _, id := range ids {
		if id != 0 {
			return true
		}
	}
	return false
}

func selectReleaseTaskRunIDs(tx *sql.Tx, taskSet map[int64]struct{}) ([]int64, error) {
	if len(taskSet) == 0 {
		return nil, nil
	}
	rows, err := tx.Query(`SELECT id, task_id FROM release_task_run ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("读取 release_task_run: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id, taskID int64
		if err := rows.Scan(&id, &taskID); err != nil {
			return nil, fmt.Errorf("读取 release_task_run: %w", err)
		}
		if _, ok := taskSet[taskID]; ok {
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取 release_task_run: %w", err)
	}
	return ids, nil
}

func selectReleaseSignRequestIDs(tx *sql.Tx, taskSet, runSet map[int64]struct{}) ([]int64, error) {
	if len(taskSet) == 0 && len(runSet) == 0 {
		return nil, nil
	}
	rows, err := tx.Query(`SELECT id, task_id, task_run_id FROM release_sign_request ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("读取 release_sign_request: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id, taskID, taskRunID int64
		if err := rows.Scan(&id, &taskID, &taskRunID); err != nil {
			return nil, fmt.Errorf("读取 release_sign_request: %w", err)
		}
		_, taskMatched := taskSet[taskID]
		_, runMatched := runSet[taskRunID]
		if taskMatched || runMatched {
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取 release_sign_request: %w", err)
	}
	return ids, nil
}

func executeResourceReset(tx *sql.Tx, plan *resourceResetPlan) error {
	deletes := []struct {
		table string
		query string
	}{
		{"resource_log", `DELETE FROM resource_log`},
		{"action_log", `DELETE FROM action_log`},
		{"ticket_log", `DELETE FROM ticket_log WHERE ticket_id IN (SELECT id FROM ticket WHERE resource_id IS NOT NULL)`},
		{"ticket", `DELETE FROM ticket WHERE resource_id IS NOT NULL`},
	}
	for _, item := range deletes {
		if err := execResetDelete(tx, item.table, plan.counts[item.table], item.query); err != nil {
			return err
		}
	}
	if err := deleteResetIDs(tx, "release_sign_request", plan.releaseSignIDs); err != nil {
		return err
	}
	if err := deleteResetIDs(tx, "release_task_run", plan.releaseTaskRunIDs); err != nil {
		return err
	}
	if err := deleteResetIDs(tx, "release_task", plan.releaseTaskIDs); err != nil {
		return err
	}
	deletes = []struct {
		table string
		query string
	}{
		{"diagnosis_connection_resource", `DELETE FROM diagnosis_connection_resource`},
		{"diagnosis_run", `DELETE FROM diagnosis_run WHERE resource_id IS NOT NULL`},
		{"resource", `DELETE FROM resource`},
	}
	for _, item := range deletes {
		if err := execResetDelete(tx, item.table, plan.counts[item.table], item.query); err != nil {
			return err
		}
	}
	return nil
}

func execResetDelete(tx *sql.Tx, table string, expected int64, query string, args ...any) error {
	res, err := tx.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("清理 %s: %w", table, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("读取 %s 删除行数: %w", table, err)
	}
	if affected != expected {
		return fmt.Errorf("清理 %s 行数不一致: 预期 %d，实际 %d", table, expected, affected)
	}
	return nil
}

func deleteResetIDs(tx *sql.Tx, table string, ids []int64) error {
	var total int64
	for start := 0; start < len(ids); start += resetDeleteBatchSize {
		end := start + resetDeleteBatchSize
		if end > len(ids) {
			end = len(ids)
		}
		batch := ids[start:end]
		placeholders := make([]string, len(batch))
		args := make([]any, len(batch))
		for i, id := range batch {
			placeholders[i] = "?"
			args[i] = id
		}
		query := "DELETE FROM " + table + " WHERE id IN (" + strings.Join(placeholders, ",") + ")"
		res, err := tx.Exec(rebind(query), args...)
		if err != nil {
			return fmt.Errorf("清理 %s: %w", table, err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("读取 %s 删除行数: %w", table, err)
		}
		total += affected
	}
	if total != int64(len(ids)) {
		return fmt.Errorf("清理 %s 行数不一致: 预期 %d，实际 %d", table, len(ids), total)
	}
	return nil
}
