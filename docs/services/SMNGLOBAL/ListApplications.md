# ListApplications

查询应用列表。

- 云服务：SMNGLOBAL（SMNGLOBAL）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/applications`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID。
  --application_id
    optional    string    query    检索的应用ID，完全匹配。
  --limit
    optional    integer    query    查询的数量限制。 取值范围：1~100，取值一般为10，20，50。功能说明：每页返回的资源个数。
  --name
    optional    string    query    检索的应用名称，完全匹配。
  --offset
    optional    integer    query    偏移量。 偏移量为一个大于0小于资源总个数的整数，表示查询该偏移量后面的所有的资源。
```

## 请求示例

1. 执行 `hcloud SMNGLOBAL ListApplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMNGLOBAL ListApplications --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "application_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud SMNGLOBAL ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  application_count
    integer    返回的Application个数。该参数不受offset和limit影响，即返回的是您账户下所有的Application个数。
  applications.[N].name
    string    应用名称。
  applications.[N].application_id
    string    应用的唯一标识ID。
  applications.[N].remark
    string    应用备注。
  applications.[N].create_time
    string    应用创建时间。
  applications.[N].update_time
    string    应用最后一次更新时间。
  applications.[N].package_name
    string    终端APP应用的包名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_count": 1,
  "applications": [
    {
      "application_id": "054ac1cf2c4a4ec885004e8ad433d788",
      "create_time": "string",
      "name": "smn_app_test",
      "package_name": "com.smn.test",
      "remark": "测试应用",
      "update_time": "string"
    }
  ],
  "request_id": "70d5d41cc5054b039953ddf95998fb0f"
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
