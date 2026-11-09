# UpdateDryRunConfig

更新组织策略试运行的配置。此操作只能由组织的管理账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations/dry-run-config`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --policy_type
    required    string    body    试运行策略的类型名称，service_control_policy服务控制策略。
  --root_id
    required    string    body    根的唯一标识符（ID）。
  --agency_name
    optional    string    body    委托名称。Organizations服务通过此委托将试运行日志写入用户obs桶
  --bucket_name
    optional    string    body    用户桶名称。
  --bucket_prefix
    optional    string    body    用户桶的前缀。
  --region_id
    optional    string    body    用户桶所在的region。
  --status
    optional    string    body    策略试运行的开启状态。enabled：启用；disabled 禁用。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Organizations UpdateDryRunConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations UpdateDryRunConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "string",
    "bucket_name": "string",
    "bucket_prefix": "string",
    "policy_type": "service_control_policy",
    "region_id": "string",
    "root_id": "string",
    "status": "enabled"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Organizations UpdateDryRunConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  root.root_id
    string    根的唯一标识符（ID）。
  root.status
    string    策略试运行的开启状态。enabled：启用；pending_enable：启用中；disabled：禁用；pending_disable：禁用中。
  root.bucket_name
    string    用户桶名称。
  root.region_id
    string    用户桶所在的region。
  root.bucket_prefix
    string    用户桶的前缀。
  root.agency_name
    string    委托名称。Organizations服务通过此委托将试运行日志写入用户obs桶
  root.policy_type
    string    试运行策略的类型名称，service_control_policy服务控制策略。
  root.created_at
    string    策略试运行配置的开启时间。
  root.updated_at
    string    策略试运行配置的更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "DryRunConfig": {
    "agency_name": "agency_name_string",
    "bucket_name": "scp-dry-run-log",
    "bucket_prefix": "bucket_prefix",
    "created_at": "2024-11-15T06:31:46Z",
    "policy_type": "service_control_policy",
    "region_id": "region_id",
    "root_id": "r-o1qqtqfo7xl427v7g",
    "status": "enabled",
    "updated_at": "2024-11-15T06:31:46Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
