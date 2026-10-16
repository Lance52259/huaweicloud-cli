# DeleteEndpointPermissions

批量删除实例终端节点连接白名单。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-endpoint/permissions/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --permissions.[N]
    required    array<string>    body    白名单记录列表。每个白名单记录的格式为iam:domain::授权账号ID。
    
    其中，授权账号ID是长度为32的字符串，只包含英文字母（a-f）或数字；也可为*，表示允许全部用户连接。
```

## 请求示例

1. 执行 `hcloud APIG DeleteEndpointPermissions/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG DeleteEndpointPermissions/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "permissions": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG DeleteEndpointPermissions/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N]
    array<string>    白名单记录列表。每个白名单记录的格式为iam:domain::授权账号ID。
    
    其中，授权账号ID是长度为32的字符串，只包含英文字母（a-f）或数字；也可为*，表示允许全部用户连接。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permissions": [
    "iam:domain::930ba6b0ea64457e8ed1861e596c7a9a"
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIC.7314",
  "error_msg": "Endpoint service not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9007",
  "error_msg": "Failed to execute VCPEP request"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
