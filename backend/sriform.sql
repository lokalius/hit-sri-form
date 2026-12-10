CREATE TABLE enterprises (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    -- 编号
    enterprise_id TEXT GENERATED ALWAYS AS (
      'QY-' || strftime('%Y', created_at) || '-' || printf('%03d', id)
    ) STORED NOT NULL UNIQUE,
    -- 企业名称
    enterprise_name TEXT NOT NULL,
    -- 产业领域
    industry TEXT,
    -- 所在区域
    region TEXT,
    -- 上一年度营收金额（万元）
    annual_revenue REAL,
    -- 上一年度研发金额（万元）
    annual_rd_expense REAL,
    -- 研发占营收比例（%）
    rd_ratio REAL GENERATED ALWAYS AS (
        CASE
            WHEN annual_revenue > 0
            THEN ROUND(annual_rd_expense / annual_revenue * 100, 2)
            ELSE NULL
        END
    ) VIRTUAL,
    -- 企业资质
    qualification TEXT,
    -- 合作状态
    cooperation_status TEXT,
    -- 联系人
    contact_person TEXT,
    -- 联系人职务
    contact_position TEXT,
    -- 联系电话
    contact_phone TEXT,
    -- 归口对接部门
    liaison_department TEXT,
    -- 院内对接人
    internal_contact TEXT,
    -- 走访次数
    visit_count INTEGER NOT NULL DEFAULT 0,
    -- 首次对接日期
    first_contact_date TEXT,
    -- 备注
    remarks TEXT,

    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CHECK (annual_revenue IS NULL OR annual_revenue >= 0),
    CHECK (annual_rd_expense IS NULL OR annual_rd_expense >= 0),
    CHECK (visit_count >= 0)
);

CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT GENERATED ALWAYS AS (
    'SU-' || strftime('%Y', created_at) || '-' || printf('%03d', id)
  ) STORED NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  realname TEXT NOT NULL,
  user_role TEXT NOT NULL DEFAULT 'simple',
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
