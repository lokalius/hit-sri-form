package main

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"gofr.dev/pkg/gofr"
)

type Enterprise struct {
	ID int64 `json:"id"`
	// 编号
	EnterpriseID string `json:"enterprise_id"`
	// 企业名称
	EnterpriseName string `json:"enterprise_name"`
	// 产业领域
	Industry *string `json:"industry"`
	// 所在区域
	Region *string `json:"region"`
	// 上一年度营收金额（万元）
	AnnualRevenue *float64 `json:"annual_revenue"`
	// 上一年度研发金额（万元）
	AnnualRDExpense *float64 `json:"annual_rd_expense"`
	// 研发占营收比例（%）
	RDRatio *float64 `json:"rd_ratio"`
	// 企业资质
	Qualification *string `json:"qualification"`
	// 合作状态
	CooperationStatus *string `json:"cooperation_status"`
	// 联系人
	ContactPerson *string `json:"contact_person"`
	// 联系人职务
	ContactPosition *string `json:"contact_position"`
	// 联系电话
	ContactPhone *string `json:"contact_phone"`
	// 归口对接部门
	LiaisonDepartment *string `json:"liaison_department"`
	// 院内对接人
	InternalContact *string `json:"internal_contact"`
	// 走访次数
	VisitCount int `json:"visit_count"`
	// 首次对接日期
	FirstContactDate *string `json:"first_contact_date"`
	// 备注
	Remarks   *string `json:"remarks"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

type enterpriseScanner interface {
	Scan(dest ...any) error
}

func scanEnterprise(row enterpriseScanner) (Enterprise, error) {
	var enterprise Enterprise

	var industry sql.NullString
	var region sql.NullString
	var annualRevenue sql.NullFloat64
	var annualRDExpense sql.NullFloat64
	var rdRatio sql.NullFloat64
	var qualification sql.NullString
	var cooperationStatus sql.NullString
	var contactPerson sql.NullString
	var contactPosition sql.NullString
	var contactPhone sql.NullString
	var liaisonDepartment sql.NullString
	var internalContact sql.NullString
	var firstContactDate sql.NullString

	err := row.Scan(
		&enterprise.ID, &enterprise.EnterpriseID, &enterprise.EnterpriseName,
		&industry, &region, &annualRevenue, &annualRDExpense, &rdRatio,
		&qualification, &cooperationStatus, &contactPerson, &contactPosition, &contactPhone,
		&liaisonDepartment, &internalContact, &enterprise.VisitCount, &firstContactDate,
		&enterprise.Remarks, &enterprise.CreatedAt, &enterprise.UpdatedAt,
	)
	if err != nil {
		return Enterprise{}, err
	}

	if industry.Valid {
		enterprise.Industry = &industry.String
	}
	if region.Valid {
		enterprise.Region = &region.String
	}
	if annualRevenue.Valid {
		enterprise.AnnualRevenue = &annualRevenue.Float64
	}
	if annualRDExpense.Valid {
		enterprise.AnnualRDExpense = &annualRDExpense.Float64
	}
	if rdRatio.Valid {
		enterprise.RDRatio = &rdRatio.Float64
	}
	if qualification.Valid {
		enterprise.Qualification = &qualification.String
	}
	if cooperationStatus.Valid {
		enterprise.CooperationStatus = &cooperationStatus.String
	}
	if contactPerson.Valid {
		enterprise.ContactPerson = &contactPerson.String
	}
	if contactPosition.Valid {
		enterprise.ContactPosition = &contactPosition.String
	}
	if contactPhone.Valid {
		enterprise.ContactPhone = &contactPhone.String
	}
	if liaisonDepartment.Valid {
		enterprise.LiaisonDepartment = &liaisonDepartment.String
	}
	if internalContact.Valid {
		enterprise.InternalContact = &internalContact.String
	}
	if firstContactDate.Valid {
		enterprise.FirstContactDate = &firstContactDate.String
	}

	return enterprise, nil
}

const (
	enterpriseCreate = `
		INSERT INTO enterprises (
			enterprise_name, industry, region,
			annual_revenue, annual_rd_expense, qualification,
			cooperation_status, contact_person, contact_position, contact_phone,
			liaison_department, internal_contact, visit_count,
			first_contact_date, remarks
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	enterpriseList = `
		SELECT id, enterprise_id, enterprise_name, industry, region,
			annual_revenue, annual_rd_expense, rd_ratio, qualification,
			cooperation_status, contact_person, contact_position, contact_phone,
			liaison_department, internal_contact, visit_count, first_contact_date,
			remarks, created_at, updated_at
		FROM enterprises ORDER BY id
	`
	enterpriseSelect = `
		SELECT id, enterprise_id, enterprise_name, industry, region,
			annual_revenue, annual_rd_expense, rd_ratio, qualification,
			cooperation_status, contact_person, contact_position, contact_phone,
			liaison_department, internal_contact, visit_count, first_contact_date,
			remarks, created_at, updated_at
		FROM enterprises
		WHERE 1 = 1
	`
	enterpriseGet = `
		SELECT id, enterprise_id, enterprise_name, industry, region,
			annual_revenue, annual_rd_expense, rd_ratio, qualification,
			cooperation_status, contact_person, contact_position, contact_phone,
			liaison_department, internal_contact, visit_count, first_contact_date,
			remarks, created_at, updated_at
		FROM enterprises WHERE id = ?
	`
	enterpriseUpdate = `
		UPDATE enterprises SET
			enterprise_name = ?,
			industry = ?,
			region = ?,
			annual_revenue = ?,
			annual_rd_expense = ?,
			qualification = ?,
			cooperation_status = ?,
			contact_person = ?,
			contact_position = ?,
			contact_phone = ?,
			liaison_department = ?,
			internal_contact = ?,
			visit_count = ?,
			first_contact_date = ?,
			remarks = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`
	enterpriseDelete = "DELETE FROM enterprises WHERE id = ?"
)

func createEnterprise(ctx *gofr.Context, enterprise *Enterprise) error {
	ans, err := ctx.SQL.ExecContext(ctx, enterpriseCreate,
		enterprise.EnterpriseName,
		enterprise.Industry, enterprise.Region,
		enterprise.AnnualRevenue, enterprise.AnnualRDExpense, enterprise.Qualification,
		enterprise.CooperationStatus, enterprise.ContactPerson,
		enterprise.ContactPosition, enterprise.ContactPhone,
		enterprise.LiaisonDepartment, enterprise.InternalContact,
		enterprise.VisitCount, enterprise.FirstContactDate, enterprise.Remarks,
	)
	if err != nil {
		return err
	}
	id, err := ans.LastInsertId()
	if err != nil {
		return err
	}
	enterprise.ID = id
	return nil
}

func getEnterprise(ctx *gofr.Context, id int64) (Enterprise, error) {
	enterprise := ctx.SQL.QueryRowContext(ctx, enterpriseGet, id)
	return scanEnterprise(enterprise)
}

type Between[T any] struct {
	Min *T
	Max *T
}

type EnterpriseFilter struct {
	// 编号
	EnterpriseID *string
	// 企业名称
	EnterpriseName *string
	// 产业领域
	Industry *string
	// 所在区域
	Region *string
	// 上一年度营收金额（万元）
	AnnualRevenue Between[float64]
	// 上一年度研发金额（万元）
	AnnualRDExpense Between[float64]
	// 研发占营收比例（%）
	RDRatio Between[float64]
	// 企业资质
	Qualification *string
	// 合作状态
	CooperationStatus *string
	// 联系人
	ContactPerson *string
	// 联系电话
	ContactPhone *string
	// 院内对接人
	InternalContact *string
	// 走访次数
	VisitCount Between[int]
	// 首次对接日期
	FirstContactDate Between[time.Time]
	CreatedAt        Between[time.Time]
	UpdatedAt        Between[time.Time]
}

func addBetween[T any](doAdd func(string, any), column string, value Between[T]) {
	if value.Min != nil {
		doAdd(column+" >= ?", *value.Min)
	}
	if value.Max != nil {
		doAdd(column+" <= ?", *value.Max)
	}
}

func formatTimeBetween(value Between[time.Time], layout string) Between[string] {
	var ans Between[string]
	if value.Min != nil {
		min := value.Min.Format(layout)
		ans.Min = &min
	}
	if value.Max != nil {
		max := value.Max.Format(layout)
		ans.Max = &max
	}
	return ans
}

func parseFloatBetween(ctx *gofr.Context, key string) (Between[float64], error) {
	var value Between[float64]

	if raw := ctx.Param(key + "_min"); raw != "" {
		min, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return value, fmt.Errorf("invalid %s_min: %w", key, err)
		}
		value.Min = &min
	}

	if raw := ctx.Param(key + "_max"); raw != "" {
		max, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return value, fmt.Errorf("invalid %s_max: %w", key, err)
		}
		value.Max = &max
	}

	return value, nil
}

func parseIntBetween(ctx *gofr.Context, key string) (Between[int], error) {
	var value Between[int]

	if raw := ctx.Param(key + "_min"); raw != "" {
		min, err := strconv.Atoi(raw)
		if err != nil {
			return value, fmt.Errorf("invalid %s_min: %w", key, err)
		}
		value.Min = &min
	}

	if raw := ctx.Param(key + "_max"); raw != "" {
		max, err := strconv.Atoi(raw)
		if err != nil {
			return value, fmt.Errorf("invalid %s_max: %w", key, err)
		}
		value.Max = &max
	}

	return value, nil
}

func parseTimeBetween(ctx *gofr.Context, key string, layout string) (Between[time.Time], error) {
	var value Between[time.Time]

	if raw := ctx.Param(key + "_min"); raw != "" {
		min, err := time.Parse(layout, raw)
		if err != nil {
			return value, fmt.Errorf("invalid %s_min: %w", key, err)
		}
		value.Min = &min
	}

	if raw := ctx.Param(key + "_max"); raw != "" {
		max, err := time.Parse(layout, raw)
		if err != nil {
			return value, fmt.Errorf("invalid %s_max: %w", key, err)
		}
		value.Max = &max
	}

	return value, nil
}

func parseEnterpriseFilter(ctx *gofr.Context) (EnterpriseFilter, error) {
	var filter EnterpriseFilter

	// if value := ctx.Param("enterprise_id"); value != "" {
	// 	filter.EnterpriseID = &value
	// }
	if value := ctx.Param("enterprise_name"); value != "" {
		filter.EnterpriseName = &value
	}
	if value := ctx.Param("industry"); value != "" {
		filter.Industry = &value
	}
	if value := ctx.Param("region"); value != "" {
		filter.Region = &value
	}
	if value := ctx.Param("qualification"); value != "" {
		filter.Qualification = &value
	}
	if value := ctx.Param("cooperation_status"); value != "" {
		filter.CooperationStatus = &value
	}
	// if value := ctx.Param("contact_person"); value != "" {
	// 	filter.ContactPerson = &value
	// }
	// if value := ctx.Param("contact_phone"); value != "" {
	// 	filter.ContactPhone = &value
	// }
	// if value := ctx.Param("internal_contact"); value != "" {
	// 	filter.InternalContact = &value
	// }

	// var err error
	// filter.AnnualRevenue, err = parseFloatBetween(ctx, "annual_revenue")
	// if err != nil {
	// 	return filter, err
	// }
	// filter.AnnualRDExpense, err = parseFloatBetween(ctx, "annual_rd_expense")
	// if err != nil {
	// 	return filter, err
	// }
	// filter.RDRatio, err = parseFloatBetween(ctx, "rd_ratio")
	// if err != nil {
	// 	return filter, err
	// }
	// filter.VisitCount, err = parseIntBetween(ctx, "visit_count")
	// if err != nil {
	// 	return filter, err
	// }
	// filter.FirstContactDate, err = parseTimeBetween(ctx, "first_contact_date", "2006-01-02")
	// if err != nil {
	// 	return filter, err
	// }
	// filter.CreatedAt, err = parseTimeBetween(ctx, "created_at", time.RFC3339)
	// if err != nil {
	// 	return filter, err
	// }
	// filter.UpdatedAt, err = parseTimeBetween(ctx, "updated_at", time.RFC3339)
	// if err != nil {
	// 	return filter, err
	// }

	return filter, nil
}

func selectEnterprises(ctx *gofr.Context, filter EnterpriseFilter) ([]Enterprise, error) {
	query := enterpriseSelect
	pams := make([]any, 0)

	doAdd := func(condition string, value any) {
		query += " AND " + condition
		pams = append(pams, value)
	}

	if filter.EnterpriseID != nil {
		doAdd("enterprise_id = ?", *filter.EnterpriseID)
	}
	if filter.EnterpriseName != nil && *filter.EnterpriseName != "" {
		doAdd("enterprise_name LIKE ?", "%"+*filter.EnterpriseName+"%")
	}
	if filter.Industry != nil && *filter.Industry != "" {
		doAdd("industry LIKE ?", "%"+*filter.Industry+"%")
	}
	if filter.Region != nil && *filter.Region != "" {
		doAdd("region LIKE ?", "%"+*filter.Region+"%")
	}
	if filter.Qualification != nil {
		doAdd("qualification = ?", *filter.Qualification)
	}
	if filter.CooperationStatus != nil {
		doAdd("cooperation_status = ?", *filter.CooperationStatus)
	}
	if filter.ContactPerson != nil {
		doAdd("contact_person = ?", *filter.ContactPerson)
	}
	if filter.ContactPhone != nil {
		doAdd("contact_phone = ?", *filter.ContactPhone)
	}
	if filter.InternalContact != nil {
		doAdd("internal_contact = ?", *filter.InternalContact)
	}

	addBetween(doAdd, "annual_revenue", filter.AnnualRevenue)
	addBetween(doAdd, "annual_rd_expense", filter.AnnualRDExpense)
	addBetween(doAdd, "rd_ratio", filter.RDRatio)
	addBetween(doAdd, "visit_count", filter.VisitCount)

	firstContactDate := formatTimeBetween(
		filter.FirstContactDate,
		"2026-01-01",
	)
	createdAt := formatTimeBetween(
		filter.CreatedAt,
		"2026-01-01 15:50:30",
	)
	updatedAt := formatTimeBetween(
		filter.UpdatedAt,
		"2026-01-01 15:50:30",
	)

	addBetween(doAdd, "first_contact_date", firstContactDate)
	addBetween(doAdd, "created_at", createdAt)
	addBetween(doAdd, "updated_at", updatedAt)

	query += " ORDER BY id"

	rows, err := ctx.SQL.QueryContext(ctx, query, pams...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	enterprises := make([]Enterprise, 0)
	for rows.Next() {
		enterprise, err := scanEnterprise(rows)
		if err != nil {
			return nil, err
		}
		enterprises = append(enterprises, enterprise)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return enterprises, nil
}

func updateEnterprise(ctx *gofr.Context, enterprise *Enterprise) error {
	ans, err := ctx.SQL.ExecContext(ctx, enterpriseUpdate,
		enterprise.EnterpriseName,
		enterprise.Industry,
		enterprise.Region,
		enterprise.AnnualRevenue,
		enterprise.AnnualRDExpense,
		enterprise.Qualification,
		enterprise.CooperationStatus,
		enterprise.ContactPerson,
		enterprise.ContactPosition,
		enterprise.ContactPhone,
		enterprise.LiaisonDepartment,
		enterprise.InternalContact,
		enterprise.VisitCount,
		enterprise.FirstContactDate,
		enterprise.Remarks,
		enterprise.ID,
	)
	if err != nil {
		return err
	}
	affected, err := ans.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func deleteEnterprise(ctx *gofr.Context, id int64) error {
	ans, err := ctx.SQL.ExecContext(ctx, enterpriseDelete, id)
	if err != nil {
		return err
	}
	affected, err := ans.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func registerEnterpriseRoutes(app *gofr.App) {
	app.GET("/enterprise", func(ctx *gofr.Context) (any, error) {
		filter, err := parseEnterpriseFilter(ctx)
		if err != nil {
			return nil, err
		}
		return selectEnterprises(ctx, filter)
	})
	app.POST("/enterprise", func(ctx *gofr.Context) (any, error) {
		var enterprise Enterprise
		if err := ctx.Bind(&enterprise); err != nil {
			return nil, err
		}
		if err := createEnterprise(ctx, &enterprise); err != nil {
			return nil, err
		}
		return enterprise, nil
	})
	app.GET("/enterprise/{id}", func(ctx *gofr.Context) (any, error) {
		id, err := strconv.ParseInt(ctx.PathParam("id"), 10, 64)
		if err != nil {
			return nil, err
		}
		return getEnterprise(ctx, id)
	})
	app.PUT("/enterprise", func(ctx *gofr.Context) (any, error) {
		var enterprise Enterprise
		if err := ctx.Bind(&enterprise); err != nil {
			return nil, err
		}
		return nil, updateEnterprise(ctx, &enterprise)
	})
	app.DELETE("/enterprise/{id}", func(ctx *gofr.Context) (any, error) {
		id, err := strconv.ParseInt(ctx.PathParam("id"), 10, 64)
		if err != nil {
			return nil, err
		}
		return nil, deleteEnterprise(ctx, id)
	})
}
