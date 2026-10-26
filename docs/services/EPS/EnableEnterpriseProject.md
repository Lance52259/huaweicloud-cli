# EnableEnterpriseProject

启用企业项目。

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`POST /v1.0/enterprise-projects/{{enterprise_project_id}}/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --enterprise_project_id
    required    string    path    企业项目ID，不能为0。
  --action
    required    string    body    启用操作
```

## 请求示例

```bash
hcloud EPS EnableEnterpriseProject --cli-profile=profileName --enterprise_project_id=value --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
