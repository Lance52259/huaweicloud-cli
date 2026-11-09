# MigrateCompositeHosts

按企业项目迁移防护域名，仅专业版与独享版支持该功能

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/composite-waf/hosts/migration`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    required    string    query    当前企业项目ID
  --target_enterprise_project_id
    required    string    query    迁移的目标企业项目ID
  --host_ids.[N]
    required    array<string>    body    host_id列表
  --policy_id
    required    string    body    策略ID（目标企业项目下的策略ID）
  --certificate_id
    optional    string    body    证书ID（目标企业项目下的证书ID）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF MigrateCompositeHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF MigrateCompositeHosts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "certificate_id": "string",
    "host_ids": [
      {}
    ],
    "policy_id": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "target_enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF MigrateCompositeHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  host_ids.[N]
    array<string>    host_id列表
  policy_id
    string    策略ID（目标企业项目下的策略ID）
  certificate_id
    string    证书ID（目标企业项目下的证书ID）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "host_ids": [
    "6cc26af071de46479840b41c143bb79b"
  ],
  "policy_id": "b97ce5d4e38d4eaf94d65be7372974a8"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
