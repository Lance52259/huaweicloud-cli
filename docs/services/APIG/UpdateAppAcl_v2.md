# UpdateAppAcl

设置凭据的访问控制。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/{{app_id}}/app-acl`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    凭据编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --app_acl_type
    required    string    body    类型
    - PERMIT：白名单类型
    - DENY：黑名单类型
  --app_acl_values.[N]
    required    array<string>    body    ACL策略值，支持IP、IP范围和CIDR方式。IP范围以英文中划线分隔。
```

## 请求示例

1. 执行 `hcloud APIG UpdateAppAcl/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateAppAcl/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_acl_type": "value",
    "app_acl_values": [
      {}
    ]
  },
  "path": {
    "app_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG UpdateAppAcl/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  app_id
    string    APP编号
  app_acl_type
    string    类型
    - PERMIT：白名单类型
    - DENY：黑名单类型
  app_acl_values.[N]
    array<string>    ACL策略值，支持IP、IP范围和CIDR方式。IP范围以英文中划线分隔。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_acl_type": "PERMIT",
  "app_acl_values": [
    "192.168.0.1",
    "192.168.0.5-192.168.0.10",
    "192.168.0.100/28"
  ],
  "app_id": "9ed8b7fe84224de681e7d7a5587e76dc"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:app_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3004",
  "error_msg": "App 9ed8b7fe84224de681e7d7a5587e76dc does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
