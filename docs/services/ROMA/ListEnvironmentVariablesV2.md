# ListEnvironmentVariablesV2

查询分组下的所有环境变量的列表。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/env-variables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --group_id
    required    string    query    API分组编号
  --env_id
    optional    string    query    环境编号
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，多个参数需要支持精确匹配时参数之间使用“,”隔开。
    
    目前仅支持variable_name。
  --variable_name
    optional    string    query    变量名
```

## 请求示例

1. 执行 `hcloud ROMA ListEnvironmentVariablesV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListEnvironmentVariablesV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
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
hcloud ROMA ListEnvironmentVariablesV2 --cli-profile=profileName --cli-jsonInput=request.json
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
  variables.[N]
    array<string>    本次返回的环境变量列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "size": 2,
  "total": 2,
  "variables": [
    {
      "env_id": "cca3616af3684b329064b2a631cb3eeb",
      "group_id": "73c58022f20d495aa18885d718647f09",
      "id": "09ab8135722440b9bf5d107f2a09d409",
      "variable_name": "port",
      "variable_value": "8080"
    },
    {
      "env_id": "7a1ad0c350844ee69479b47df9a881cb",
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "id": "25054838a624400bbf2267cf5b3a3f70",
      "variable_name": "address",
      "variable_value": "192.168.1.5"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
