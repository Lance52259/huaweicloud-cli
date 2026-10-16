# ListApplicationDetails

查询应用详情。

- 云服务：SMNGLOBAL（SMNGLOBAL）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/applications/{{application_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    path    应用的唯一标识ID。
  --domain_id
    required    string    path    租户账号ID。
```

## 请求示例

```bash
hcloud SMNGLOBAL ListApplicationDetails --cli-profile=profileName --application_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  name
    string    应用名称。
  application_id
    string    应用的唯一标识ID。
  create_time
    string    创建时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  update_time
    string    更新时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  remark
    string    应用备注。
  package_name
    string    终端APP应用创建的包名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_id": "9842de6e3c1d46018f0919b5fe6bb509",
  "create_time": "2023-07-16T16:16:44Z",
  "name": "smn_app_test",
  "package_name": "com.smn.test",
  "remark": "string",
  "request_id": "aaa2743a8d5541cda573e41b78f3e354",
  "update_time": "2023-07-16T16:16:44Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
