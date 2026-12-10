import {useState} from "preact/hooks";
import {Button, Card, Form, Input, Modal, Typography, message} from "antd";
import type {FormProps} from "antd";

const backUrl = "http://127.0.0.1:8000"

interface User {
  id: number;
  username: string;
  realname: string;
  role: string;
  created_at: string;
  updated_at: string;
}

interface LoginRequest {
  username: string;
  password: string;
}

interface LoginFormProps {
  onSuccess?: (user: User) => void;
}

const LoginForm = function (props: LoginFormProps) {
  const [loading, setLoading] = useState(false);

  const onFinish: FormProps<LoginRequest>["onFinish"] = async function (values) {
    setLoading(true);
    try {
      const response = await fetch(`${backUrl}/login`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        body: JSON.stringify(values)
      });
      const data = await response.json();
      if (!response.ok) {
        throw new Error(data.error || data.message || "登录失败");
      }
      message.success("登录成功");
      props.onSuccess?.(data as User);
    } catch (err) {
      message.error(err instanceof Error ? err.message : "登录失败");
    } finally {
      setLoading(false);
    }
  };

  return (
    <Card style={{"width": 400, "paddingBottom": "20px"}}>
      <Typography.Title level={3} style={{ textAlign: "center" }}>
        登录
      </Typography.Title>
      <Form<LoginRequest>
        layout="horizontal" onFinish={onFinish} requiredMark={false}
        labelCol={{"span": 5, "offset": 0}} wrapperCol={{"span": 16, "offset": 1}}>
        <Form.Item
          label="用户名" name="username"
          rules={[
            {required: true, message: "请输入用户名"}
          ]}
        >
          <Input
            placeholder="请输入用户名"
            autoComplete="username"
            maxLength={64}
          />
        </Form.Item>

        <Form.Item
          label="密码" name="password"
          rules={[
            {required: true, message: "请输入密码"}
          ]}
        >
          <Input.Password
            placeholder="请输入密码"
            autoComplete="current-password"
          />
        </Form.Item>
        <Form.Item style={{"marginBottom": 0}} wrapperCol={{"offset": 6}}>
          <Button type="primary" htmlType="submit" loading={loading}>
            登录
          </Button>
            <Typography.Link
              style={{"marginLeft": 16}}
              onClick={function () {
                location.href = "/register";
              }}>
              没有账号？注册
            </Typography.Link>
        </Form.Item>
      </Form>
    </Card>
  );
};

interface RegisterRequest {
  realname: string;
  password: string;
}

export const RegisterPage = function () {
  const [loading, setLoading] = useState(false);
  const [username, setUsername] = useState("");
  const [modalOpen, setModalOpen] = useState(false);

  const onFinish: FormProps<RegisterRequest>["onFinish"] = async function (values) {
    setLoading(true);
    try {
      const response = await fetch(`${backUrl}/register`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        body: JSON.stringify(values)
      });
      if (!response.ok) {
        throw new Error("注册失败");
      }
      const ans: {data: Record<string, string | number>} = await response.json();
      setUsername(ans.data.username as string);
      setModalOpen(true);
    } catch (err) {
      message.error(err instanceof Error ? err.message : "注册失败");
    } finally {
      setLoading(false);
    }
  };

  return <div style={{
      "minHeight": "calc(100vh - 48px)", "display": "flex",
      "alignItems": "center", "justifyContent": "center"}}>
    <Card style={{"width": 400, "paddingBottom": "20px"}}>
      <Typography.Title level={3} style={{"textAlign": "center"}}>
        注册
      </Typography.Title>
      <Form<RegisterRequest>
        layout="horizontal" onFinish={onFinish} requiredMark={false}
        labelCol={{"span": 5}} wrapperCol={{"span": 16, "offset": 1}}>
        <Form.Item
          label="姓名" name="realname"
          rules={[
            {required: true, message: "请输入姓名"}
          ]}
        >
          <Input placeholder="请输入姓名" maxLength={64} />
        </Form.Item>
        <Form.Item
          label="密码" name="password"
          rules={[
            {required: true, message: "请输入密码"},
            {
              validator: async function (_, value) {
                if (!value) {
                  return;
                }
                if (Array.from(value).length < 10) {
                  throw new Error("密码长度至少 10 位");
                }
                if (!/\p{L}/u.test(value) || !/\p{N}/u.test(value)) {
                  throw new Error("密码需同时包含字母和数字");
                }
                if (!/[\p{P}\p{S}]/u.test(value)) {
                  throw new Error("密码需包含至少一个符号");
                }
              }
            }
          ]}
        >
          <Input.Password placeholder="请输入密码" autoComplete="new-password"/>
        </Form.Item>
        <Form.Item wrapperCol={{ offset: 6 }} style={{ marginBottom: 0 }}>
          <Button type="primary" htmlType="submit" loading={loading}>
            注册
          </Button>
          <Typography.Link
            style={{ marginLeft: 16 }}
            onClick={function () {
              location.href = "/login";
            }}
          >
            返回登录
          </Typography.Link>
        </Form.Item>
      </Form>
    </Card>
    <Modal
      title="注册成功"
      open={modalOpen}
      footer={[
        <Button type="primary" key="login" onClick={function () {
          location.href = "/login";
        }}>
          前往登录
        </Button>
      ]}
      onCancel={function () {
        setModalOpen(false);
      }}
    >
      <Typography.Paragraph>
        您的用户名是：
        <Typography.Text strong copyable>{username}</Typography.Text>
      </Typography.Paragraph>
      <Typography.Text type="secondary">
        请记住您的用户名，后续登录时需要使用。
      </Typography.Text>
    </Modal>
  </div>;
};

export function LoginPage() {
  return <div style={{
      "minHeight": "calc(100vh - 48px)", "display": "flex",
      "alignItems": "center", "justifyContent": "center"}}>
      <LoginForm />
    </div>;
}