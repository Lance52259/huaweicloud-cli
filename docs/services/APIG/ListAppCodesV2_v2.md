# ListAppCodesV2

查询APP Code列表。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/{{app_id}}/app-codes`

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
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
```

## 请求示例

1. 执行 `hcloud APIG ListAppCodesV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListAppCodesV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "app_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud APIG ListAppCodesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  app_codes.[N]
    array<string>    APP Code列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_codes": [
    {
      "app_code": "GjOD3g80AABuuFeEJpVQADBlAjBh3UzC7W+gr4VJBB5BtJ4fdVOQoSvoji3gFxUDb5pWBz9wUcw9+8/bFZ1B/4pq29wCMQC0pQWX6zTndljDEl99As1pw+WntAU9xcq+ffagoH6zDpKUvdxV6Ezj8LcCcPZN6BU=",
      "app_id": "9ed8b7fe84224de681e7d7a5587e76dc",
      "create_time": "2020-07-24T02:37:24Z",
      "id": "32dc8ca22d1b4b9cb94022186880576b"
    },
    {
      "app_code": "fdc8d90a30174460a91ddacfa54d6f04c92e523a85cc4a1894f87cb13b6f572a",
      "app_id": "9ed8b7fe84224de681e7d7a5587e76dc",
      "create_time": "2020-07-24T02:31:45Z",
      "id": "b3d34f746d0847fb95138670e10207ed"
    }
  ],
  "size": 2,
  "total": 2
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
