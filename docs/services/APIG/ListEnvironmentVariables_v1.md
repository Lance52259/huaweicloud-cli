# ListEnvironmentVariables

查询分组下的所有环境变量的列表。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/env-variables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --env_id
    optional    string    query    环境编号
  --group_id
    optional    string    query    API分组编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --offset
    optional    integer    query    页码，默认值：1
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，目前仅支持name
  --variable_name
    optional    string    query    变量名
```

## 请求示例

1. 执行 `hcloud APIG ListEnvironmentVariables/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListEnvironmentVariables/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "precise_search": "value",
    "variable_name": "value"
  }
}
```

```bash
hcloud APIG ListEnvironmentVariables/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    满足条件的环境变量总数
  size
    integer    本次返回的列表长度
  variables.[N].variable_value
    string    变量值
  variables.[N].env_id
    string    环境编号
  variables.[N].group_id
    string    API分组编号
  variables.[N].id
    string    环境变量编号
  variables.[N].variable_name
    string    变量名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "size": 2,
  "total": 2,
  "variables": [
    {
      "env_id": "cca3616a-f368-4b32-9064-b2a631cb3eeb",
      "group_id": "73c58022-f20d-495a-a188-85d718647f09",
      "id": "09ab8135-7224-40b9-bf5d-107f2a09d409",
      "variable_name": "port",
      "variable_value": "8080"
    },
    {
      "env_id": "cca3616a-f368-4b32-9064-b2a631cb3eeb",
      "group_id": "73c58022-f20d-495a-a188-85d718647f09",
      "id": "104185e5-3e8f-4c63-a7e5-ef4117bf870c",
      "variable_name": "address",
      "variable_value": "192.168.1.5"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
