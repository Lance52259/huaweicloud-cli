# CreateApplication

创建应用。单个租户下最多可创建100个应用。

- 云服务：SMNGLOBAL（SMNGLOBAL）
- 接口版本：v2
- 请求方式：`POST /v2/{{domain_id}}/applications`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID。
  --name
    required    string    body    应用名称。
  --package_name
    required    string    body    应用的包名。
  --remark
    optional    string    body    应用备注。
```

## 请求示例

1. 执行 `hcloud SMNGLOBAL CreateApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMNGLOBAL CreateApplication --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "package_name": "value",
    "remark": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud SMNGLOBAL CreateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  application_id
    string    应用的唯一标识ID。
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "application_id": "9842de6e3c1d46018f0919b5fe6bb509",
  "request_id": "5e16de057e994fbebaf65e0622ffca0b"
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
