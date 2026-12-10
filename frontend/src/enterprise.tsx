import {useEffect, useState} from "preact/hooks";
import {
  Button, Card, Col, DatePicker, Form, Input, InputNumber,
  Modal, Row, Select, Space, Table, message} from "antd";
import type {TableProps} from "antd";
import dayjs from "dayjs";
import type {Dayjs} from "dayjs";
const {TextArea} = Input;

const backUrl = "http://127.0.0.1:8000"

interface EnterpriseInfo {
  id: number;
  enterprise_id: string;
  enterprise_name: string;
  industry: string | null;
  region: string | null;
  annual_revenue: number | null;
  annual_rd_expense: number | null;
  rd_ratio: number | null;
  qualification: string | null;
  cooperation_status: string | null;
  contact_person: string | null;
  contact_position: string | null;
  contact_phone: string | null;
  liaison_department: string | null;
  internal_contact: string | null;
  visit_count: number;
  first_contact_date: string | null;
  remarks: string | null;
}

type EnterpriseInfoForm = Omit<EnterpriseInfo, "first_contact_date"> & {
  first_contact_date: Dayjs | null;
};

const cooperationOptions = [
  { label: "未合作", value: "未合作" },
  { label: "在谈", value: "在谈" },
  { label: "已合作", value: "已合作" },
  { label: "战略合作伙伴", value: "战略合作伙伴" }
];

interface EnterpriseFormProps {
  mode: "create" | "edit",
  initialValues?: Partial<EnterpriseInfoForm>;
  onSuccess?: () => void;
}

const EnterpriseForm = function (props: EnterpriseFormProps) {
  const {mode, initialValues} = props;

  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);

  const annualRDExpense = Form.useWatch("annual_rd_expense", form);
  const annualRevenue = Form.useWatch("annual_revenue", form);
  const rdRatio = annualRevenue == null || annualRevenue === 0 || annualRDExpense == null
    ? null : Number(((annualRDExpense / annualRevenue) * 100).toFixed(2));

  useEffect(function () {
    if (initialValues) {
      form.setFieldsValue(initialValues);
    }
  }, [initialValues]);

  async function handleSubmit(vals: EnterpriseInfoForm) {
    const payload: EnterpriseInfo = {
      id: initialValues?.id ?? 0, enterprise_id: initialValues?.enterprise_id ?? "0",
      enterprise_name: vals.enterprise_name,
      industry: vals.industry ?? null,
      region: vals.region ?? null,
      annual_revenue: vals.annual_revenue ?? null,
      annual_rd_expense: vals.annual_rd_expense ?? null,
      rd_ratio: rdRatio,
      qualification: vals.qualification ?? null,
      cooperation_status: vals.cooperation_status ?? null,
      contact_person: vals.contact_person ?? null,
      contact_position: vals.contact_position ?? null,
      contact_phone: vals.contact_phone ?? null,
      liaison_department: vals.liaison_department ?? null,
      internal_contact: vals.internal_contact ?? null,
      visit_count: vals.visit_count ?? 0,
      first_contact_date: vals.first_contact_date
        ? vals.first_contact_date.format("YYYY-MM-DD HH:mm:ss")
        : null,
      remarks: vals.remarks ?? null
    };
    setLoading(true);

    try {
      const response = mode === "create"
        ? await fetch(`${backUrl}/enterprise`, {
          method: "POST",
          headers: {
            "Content-Type": "application/json"
          },
          body: JSON.stringify(payload)
        })
        : await fetch(`${backUrl}/enterprise`, {
          method: "PUT",
          headers: {
            "Content-Type": "application/json"
          },
          body: JSON.stringify(payload)
        });
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`);
      }
      message.success(mode === "create" ? "企业信息提交成功" : "企业信息修改成功");
      form.resetFields();
      props.onSuccess?.();
    } catch (error) {
      console.error(error);
      message.error("提交失败，请检查接口配置");
    } finally {
      setLoading(false);
    }
  }

  function handleFinishFailed() {
    message.warning("请检查表单中的必填项目");
  }

  return <Form
    form={form} layout="vertical"
    onFinish={handleSubmit} onFinishFailed={handleFinishFailed}
    initialValues={props.initialValues}>
    <Space orientation="vertical" size="large" style={{"width": "100%"}}>
      <Card title="基本信息">
        <Row gutter={24}>
          <Col xs={24} md={12}>
            <Form.Item
              label="企业名称" name="enterprise_name"
              rules={[{"required": true, "message": "请输入企业名称"}]}>
              <Input placeholder="请输入企业名称" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label="产业领域" name="industry">
              <Input placeholder="请输入产业领域" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item
              label="所在区域" name="region"
              rules={[{required: true, message: "请输入企业名称"}]}>
              <Input placeholder="请输入所在区域" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label="企业资质" name="qualification">
              <Input placeholder="请输入企业资质" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label="合作状态" name="cooperation_status">
              <Select allowClear placeholder="请选择合作状态" options={cooperationOptions}>
              </Select>
            </Form.Item>
          </Col>
        </Row>
      </Card>

      <Card title="经营与研发情况">
        <Row gutter={24}>
          <Col xs={24} md={8}>
            <Form.Item label="上一年度营收（万元）" name="annual_revenue">
              <InputNumber
                style={{"width": "100%"}}
                min={0} precision={2} placeholder="请输入营收金额"></InputNumber>
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label="上一年度研发金额（万元）" name="annual_rd_expense">
              <InputNumber
                style={{"width": "100%"}}
                min={0} precision={2} placeholder="请输入研发金额"></InputNumber>
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label="研发占营收比例（%）">
              <InputNumber
                style={{"width": "100%"}} disabled={true}
                precision={2} value={rdRatio}></InputNumber>
            </Form.Item>
          </Col>
        </Row>
      </Card>

      <Card title="联系人信息">
        <Row gutter={24}>
          <Col xs={24} md={8}>
            <Form.Item label="联系人" name="contact_person">
              <Input placeholder="请输入联系人姓名" />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label="联系人职务" name="contact_position">
              <Input placeholder="请输入联系人职务" />
            </Form.Item>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item label="联系电话" name="contact_phone">
              <Input placeholder="请输入联系电话" />
            </Form.Item>
          </Col>
        </Row>
      </Card>

      <Card title="对接与走访信息">
        <Row gutter={24}>
          <Col xs={24} md={12}>
            <Form.Item label="归口对接部门" name="liaison_department">
              <Input placeholder="请输入归口对接部门" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label="院内对接人" name="internal_contact">
              <Input placeholder="请输入院内对接人" />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label="走访次数" name="visit_count">
              <InputNumber
                min={0}
                precision={0}
                style={{"width": "100%"}}
                placeholder="请输入走访次数"
              />
            </Form.Item>
          </Col>
          <Col xs={24} md={12}>
            <Form.Item label="首次对接日期" name="first_contact_date">
              <DatePicker
                style={{"width": "100%"}}
                placeholder="请选择首次对接日期"
                format="YYYY-MM-DD"
              />
            </Form.Item>
          </Col>
        </Row>
      </Card>

      <Card title="其他信息">
        <Form.Item label="备注" name="remarks">
          <TextArea
            rows={4}
            placeholder="请输入备注信息"
            maxLength={1000}
            showCount
          />
        </Form.Item>
      </Card>

      <div style={{"display": "flex", "justifyContent": "flex-end"}}>
        <Space>
          <Button onClick={() => form.resetFields()}>
            重置
          </Button>
          <Button type="primary" htmlType="submit" loading={loading}>
            提交企业信息
          </Button>
        </Space>
      </div>

    </Space>
  </Form>;
}

interface EnterpriseTableProps {
  filters?: EnterpriseFilters;
  refreshKey?: number;
  onEdit?: (record: EnterpriseInfo) => void;
}

const EnterpriseTable = function (props: EnterpriseTableProps) {
  const {filters, refreshKey} = props;

  const columns: TableProps<EnterpriseInfo>["columns"] = [
    {title: "ID", dataIndex: "id", width: 70, fixed: "left"},
    {title: "企业编号", dataIndex: "enterprise_id", width: 140, fixed: "left"},
    {title: "企业名称", dataIndex: "enterprise_name"},
    {
      title: "产业领域",
      dataIndex: "industry",
      width: 120
    },
    {
      title: "所在区域",
      dataIndex: "region",
      width: 120
    },
    {
      title: "上一年度营收（万元）",
      dataIndex: "annual_revenue",
      width: 160,
      align: "right"
    },
    {
      title: "上一年度研发金额（万元）",
      dataIndex: "annual_rd_expense",
      width: 180,
      align: "right"
    },
    {
      title: "研发占营收比例（%）",
      dataIndex: "rd_ratio",
      width: 150,
      align: "right",
      render: function (value: number | null) {
        return value == null ? "-" : `${value.toFixed(2)}%`;
      }
    },
    {
      title: "企业资质",
      dataIndex: "qualification",
      width: 160
    },
    {
      title: "合作状态",
      dataIndex: "cooperation_status",
      width: 120
    },
    {
      title: "联系人",
      dataIndex: "contact_person",
      width: 100
    },
    {
      title: "联系人职务",
      dataIndex: "contact_position",
      width: 120
    },
    {
      title: "联系电话",
      dataIndex: "contact_phone",
      width: 140
    },
    {
      title: "归口对接部门",
      dataIndex: "liaison_department",
      width: 140
    },
    {
      title: "院内对接人",
      dataIndex: "internal_contact",
      width: 110
    },
    {
      title: "走访次数",
      dataIndex: "visit_count",
      width: 100,
      align: "right"
    },
    {
      title: "首次对接日期",
      dataIndex: "first_contact_date",
      width: 160
    },
    {
      title: "备注",
      dataIndex: "remarks",
      width: 200,
      ellipsis: true
    },
    {
      title: "操作",
      key: "action",
      width: 100,
      fixed: "right",
      render: function (_, record) {
        return (
          <Button
            type="link"
            onClick={function () {
              props.onEdit?.(record);
            }}
          >
            修改
          </Button>
        );
      }
    }
  ];

  const [data, setData] = useState<EnterpriseInfo[]>([]);
  const [loading, setLoading] = useState(false);

  async function fetchEnterprises() {
    setLoading(true);
    try {
      const params = new URLSearchParams();
      if (filters.enterprise_name) {
        params.set("enterprise_name", filters.enterprise_name);
      }
      if (filters.industry) {
        params.set("industry", filters.industry);
      }
      if (filters.region) {
        params.set("region", filters.region);
      }
      if (filters.qualification) {
        params.set("qualification", filters.qualification);
      }
      if (filters.cooperation_status) {
        params.set("cooperation_status", filters.cooperation_status);
      }
      const response = await fetch(
        `${backUrl}/enterprise?${params.toString()}`,
        { method: "GET" }
      );
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`);
      }
      const ans: {data: EnterpriseInfo[]} = await response.json();
      setData(ans.data);
    } catch (error) {
      console.error(error);
      message.error("获取企业数据失败");
    } finally {
      setLoading(false);
    }
  }

  useEffect(function () {
    fetchEnterprises();
  }, [filters, refreshKey]);

  return <Table
      rowKey="id" columns={columns} dataSource={data}
      loading={loading}
      scroll={{x: "max-content"}}
      pagination={{
        defaultPageSize: 30,
        showSizeChanger: false,
        showTotal: function (total) {
          return `共 ${total} 条记录`;
        }
      }}
      size="middle"
    ></Table>;
}

interface EnterpriseFilters {
  enterprise_name?: string;
  industry?: string;
  region?: string;
  qualification?: string;
  cooperation_status?: string;
}

export const Enterprise = function () {
  const [form] = Form.useForm<EnterpriseFilters>();
  const [filters, setFilters] = useState<EnterpriseFilters>({});
  const [modalOpen, setModalOpen] = useState(false);
  const [editingRecord, setEditingRecord] = useState<EnterpriseInfoForm | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);

  function handleSearch(values: EnterpriseFilters) {
    setFilters(values);
  }

  function handleReset() {
    form.resetFields();
    setFilters({});
  }

  function handleCreate() {
    setEditingRecord(null);
    setModalOpen(true);
  }

  function handleEdit(record: EnterpriseInfo) {
    setEditingRecord({
      ...record,
      first_contact_date: record.first_contact_date
        ? dayjs(record.first_contact_date)
        : null
    });
    setModalOpen(true);
  }

  function handleSuccess() {
    setModalOpen(false);
    setEditingRecord(null);
    setRefreshKey(function (value) {
      return value + 1;
    });
  }

  return <div style={{"padding": 24}}>
    <Space orientation="vertical" size="large" style={{"width": "100%"}}>
      <Card>
        <Form form={form} layout="vertical" onFinish={handleSearch}>
          <Row gutter={24}>
            <Col xs={24} md={8}>
              <Form.Item label="企业名称" name="enterprise_name">
                <Input placeholder="请输入企业名称" allowClear/>
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item label="产业领域" name="industry">
                <Input placeholder="请输入产业领域" allowClear/>
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item label="所在区域" name="region">
                <Input placeholder="请输入所在区域" allowClear />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item label="企业资质" name="qualification">
                <Input placeholder="请输入企业资质" allowClear />
              </Form.Item>
            </Col>
            <Col xs={24} md={8}>
              <Form.Item label="合作状态" name="cooperation_status">
                <Select allowClear placeholder="请选择合作状态" options={cooperationOptions}/>
              </Form.Item>
            </Col>
          </Row>
          <div style={{ display: "flex", justifyContent: "flex-end" }}>
            <Space>
              <Button onClick={handleReset}>重置</Button>
              <Button type="primary" htmlType="submit">搜索</Button>
            </Space>
          </div>
        </Form>
      </Card>

      <div style={{display: "flex", justifyContent: "flex-end"}}>
        <Button type="primary" onClick={handleCreate}>
          创建
        </Button>
      </div>

      <EnterpriseTable filters={filters} refreshKey={refreshKey} onEdit={handleEdit}/>
    </Space>

    <Modal
      title="创建企业" open={modalOpen}
      onCancel={function () {
        setModalOpen(false);
        setEditingRecord(null);
      }}
      footer={null} width={900}>
      <EnterpriseForm
        mode={editingRecord ? "edit" : "create"}
        initialValues={editingRecord ?? undefined}
        onSuccess={handleSuccess}
      />
    </Modal>
  </div>;
}
