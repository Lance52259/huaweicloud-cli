# ListStatisticsRomaApp

查询统计时长内所有或某个应用请求的指标统计值。

受限使用，如有疑问请联系技术工程师。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/statistics/roma-app`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --consumer_app_id
    optional    string    query    调用应用编号
    查询模式为APP时必填
  --cycle
    optional    string    query    查询统计周期
    * minute：分钟
    * hour：小时
    * day：天
  --duration
    optional    string    query    统计时长格式：整数+单位（m、h），m：分钟，h：小时，可支持小时与分钟的组合。例如：1h或2h45m
    * 同时给定start_time和end_time优先查询[start_time, end_time]
    * start_time不存在，end_time和duration存在且合法，则查询区间为[end_time - duration, end_time]
    * start_time和end_time不存在，duration存在且合法，令end_time=now，则查询区间为[end_time - duration, end_time]
    * start_time，end_time和duration都不存在，报错missing time range parameters。
  --end_time
    optional    string    query    结束时间，格式：2020-06-18 23:00:00
  --mode
    optional    string    query    查询模式，默认为INSTANCE
    * ALL：实例下所有调用应用，要求主帐号权限
    * APP：指定调用应用
    * INSTANCE：实例，默认值
    
    注意：mode = APP或ALL时，接口响应中不返回cycle，api_id，group_id，roma_app_id，provider，register_time，status字段，且当cycle为HOUR和DAY时，接口响应中不返回req_time字段，若不填写consumer_app_id或roma_app_id，则要求主帐号权限才能调用成功
  --roma_app_id
    optional    string    query    集成应用编号，查询模式为INSTANCE时生效
  --start_time
    optional    string    query    开始时间，格式：2020-06-18 10:00:01
```

## 请求示例

1. 执行 `hcloud ROMA ListStatisticsRomaApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListStatisticsRomaApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "consumer_app_id": "value",
    "cycle": "value",
    "duration": "value",
    "end_time": "value",
    "mode": "value",
    "roma_app_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud ROMA ListStatisticsRomaApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  start_time
    integer    统计起始时间UTC的时间戳
  end_time
    integer    统计结束时间UTC的时间戳
  list.[N]
    array<string>    APP维度下不同周期指标列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "APIG.0000",
  "end_time": 1599616186,
  "list": [
    {
      "avg_backend_latency": 0,
      "avg_inner_latency": 0,
      "avg_latency": 0,
      "current_minute": 1599552000,
      "input_throughput": 2990,
      "max_backend_latency": 0,
      "max_inner_latency": 0,
      "max_latency": 0,
      "output_throughput": 1695,
      "req_count": 5,
      "req_count2xx": 0,
      "req_count4xx": 0,
      "req_count5xx": 5,
      "req_count_error": 5,
      "req_time": ""
    }
  ],
  "start_time": 1599112186
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:api_id. Please refer to the support documentation"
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
  "error_msg": "API 39bce6d25a3f470e8cf7b2c97174f7d9 does not exist"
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
