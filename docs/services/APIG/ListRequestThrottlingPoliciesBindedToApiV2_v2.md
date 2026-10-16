# ListRequestThrottlingPoliciesBindedToApiV2

查询某个API绑定的流控策略列表。每个环境上应该最多只有一个流控策略。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/throttle-bindings/binded-throttles`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --api_id
    required    string    query    API编号
  --env_id
    optional    string    query    绑定的环境编号
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --throttle_id
    optional    string    query    流控策略的编号
  --throttle_name
    optional    string    query    流控策略的名称
```

## 请求示例

1. 执行 `hcloud APIG ListRequestThrottlingPoliciesBindedToApiV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListRequestThrottlingPoliciesBindedToApiV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "api_id": "value",
    "env_id": "value",
    "limit": 1,
    "offset": 1,
    "throttle_id": "value",
    "throttle_name": "value"
  }
}
```

```bash
hcloud APIG ListRequestThrottlingPoliciesBindedToApiV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  throttles.[N]
    array<string>    本次查询返回的流控策略列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "size": 1,
  "throttles": [
    {
      "api_call_limits": 800,
      "app_call_limits": 300,
      "bind_id": "3e06ac135e18477e918060d3c59d6f6a",
      "bind_num": 0,
      "bind_time": "2020-08-03T12:25:52Z",
      "create_time": "2020-07-31T08:44:02Z",
      "enable_adaptive_control": "FALSE",
      "env_name": "RELEASE",
      "id": "3437448ad06f4e0c91a224183116e965",
      "ip_call_limits": 600,
      "is_inclu_special_throttle": 2,
      "name": "throttle_demo",
      "remark": "Total: 800 calls/second; user: 500 calls/second; app: 300 calls/second; IP address: 600 calls/second",
      "time_interval": 1,
      "time_unit": "SECOND",
      "type": 1,
      "user_call_limits": 500
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:throttle_name. Please refer to the support documentation"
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
  "error_code": "APIG.3002",
  "error_msg": "API 5f918d104dc84480a75166ba99efff21 does not exist"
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
