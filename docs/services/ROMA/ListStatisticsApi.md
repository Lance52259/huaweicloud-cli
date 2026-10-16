# ListStatisticsApi

查询某个实例下的API统计信息。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/statistics/api`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --api_id
    optional    string    query    API编号，查询模式为API时必填
  --cycle
    optional    string    query    查询统计周期
    * minute：分钟
    * hour：小时
    * day：天
    
    例如，cycle=hour，duration=2h是指查询范围两小时以内，一小时一次数据采样，采样到的数据值为一小时内的累计值。
  --duration
    optional    string    query    统计时长格式：整数+单位（m、h），m：分钟，h：小时，可支持小时与分钟的组合。例如：1h或2h45m
    * 同时给定start_time和end_time优先查询[start_time, end_time]
    * start_time不存在，end_time和duration存在且合法，则查询区间为[end_time - duration, end_time]
    * start_time和end_time不存在，duration存在且合法，令end_time=now，则查询区间为[end_time - duration, end_time]
    * start_time，end_time和duration都不存在，报错missing time range parameters。
    * duration最长查询范围：小时最长支持72小时，分钟最长支持90分钟。
  --end_time
    optional    string    query    结束时间，格式：2020-06-18 23:00:00
  --mode
    optional    string    query    查询模式，默认为INSTANCE
    * ALL：实例下所有调用应用，要求主帐号权限
    * APP：指定集成应用
    * API：指定API
    * INSTANCE：实例，默认值
    
    注意：mode = APP或ALL时，接口响应中不返回cycle，api_id，group_id，provider，register_time，status字段
    
    mode = INSTANCE时，若不填写api_id或roma_app_id，则要求主帐号权限才能调用成功
  --roma_app_id
    optional    string    query    集成应用编号，查询模式为APP时必填
  --start_time
    optional    string    query    开始时间，格式：2020-06-18 10:00:01
```

## 请求示例

1. 执行 `hcloud ROMA ListStatisticsApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListStatisticsApi --skeleton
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
hcloud ROMA ListStatisticsApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  start_time
    integer    开始时间的UTC的时间戳
  end_time
    integer    截止时间的UTC的时间戳
  list.[N]
    array<string>    统计指标的数据结构结构体
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "APIG.0000",
  "end_time": 1599616383,
  "list": [
    {
      "api_id": "85deba41aae24839b14cdc03780e8bb6",
      "avg_backend_latency": 0,
      "avg_inner_latency": 0,
      "avg_latency": 0,
      "current_minute": 1599552000,
      "cycle": "HOUR",
      "group_id": "22ea1e9d294e4349940b6452a7fd2207",
      "input_throughput": 2990,
      "max_backend_latency": 0,
      "max_inner_latency": 0,
      "max_latency": 0,
      "output_throughput": 1695,
      "provider": "2cb5460f617c4822835e38f0966d8b93",
      "register_time": "2020-09-08 17:22:22",
      "req_count": 5,
      "req_count2xx": 0,
      "req_count4xx": 0,
      "req_count5xx": 5,
      "req_count_error": 5,
      "req_time": "2020-09-08 16:00:00"
    }
  ],
  "start_time": 1599400383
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
