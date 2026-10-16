# ListRomaAppUsagesTopN

查询统计时长内所有集成应用的指标统计值TopN，要求主帐号权限。

受限使用，如有疑问请联系技术工程师。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/statistics/roma-app-usages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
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
  --start_time
    optional    string    query    开始时间，格式：2020-06-18 10:00:01
  --top_roma_app_num
    optional    integer    query    集成应用的topN
```

## 请求示例

1. 执行 `hcloud ROMA ListRomaAppUsagesTopN --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListRomaAppUsagesTopN --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cycle": "value",
    "duration": "value",
    "end_time": "value",
    "start_time": "value",
    "top_roma_app_num": 1
  }
}
```

```bash
hcloud ROMA ListRomaAppUsagesTopN --cli-profile=profileName --cli-jsonInput=request.json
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
  app_req_count.[N].app_id
    string    调用应用编号
  app_req_count.[N].app_name
    string    应用名称
  app_req_count.[N].req_count
    integer    请求总次数
  app_req_count_error.[N].app_id
    string    调用应用编号
  app_req_count_error.[N].app_name
    string    应用名称
  app_req_count_error.[N].req_count_error
    integer    请求错误次数
  app_input_throughput.[N].app_id
    string    调用应用编号
  app_input_throughput.[N].app_name
    string    应用名称
  app_input_throughput.[N].input_throughput
    integer    上行吞吐量汇总
  app_output_throughput.[N].app_id
    string    调用应用编号
  app_output_throughput.[N].app_name
    string    应用名称
  app_output_throughput.[N].output_throughput
    integer    下行吞吐量汇总
  app_avg_latency.[N].app_id
    string    调用应用编号
  app_avg_latency.[N].app_name
    string    应用名称
  app_avg_latency.[N].avg_latency
    number    平均时延时间
  app_avg_backend_latency.[N].app_id
    string    调用应用编号
  app_avg_backend_latency.[N].app_name
    string    应用名称
  app_avg_backend_latency.[N].avg_backend_latency
    number    平均后端时延时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_avg_backend_latency": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "avg_backend_latency": 0
    }
  ],
  "app_avg_latency": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "avg_latency": 0
    }
  ],
  "app_input_throughput": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "input_throughput": 2990
    }
  ],
  "app_output_throughput": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "output_throughput": 1695
    }
  ],
  "app_req_count": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "req_count": 5
    }
  ],
  "app_req_count_error": [
    {
      "app_id": "1a7b421c-6103-4fcb-a0d7-3e322e863cb0",
      "app_name": "ycs-product",
      "req_count": 5
    }
  ],
  "code": "APIG.0000",
  "end_time": 1599616511,
  "start_time": 1599508511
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
