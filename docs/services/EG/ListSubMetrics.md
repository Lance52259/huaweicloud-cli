# ListSubMetrics

查询事件订阅监控指标数据。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/metrics/sub`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --start_time
    required    integer    query    获取指标数据起始时间
  --subscription_id
    required    string    query    事件订阅id
  --end_time
    optional    integer    query    获取指标数据结束时间
  --filter
    optional    string    query    指标数据统计方式
  --period
    optional    integer    query    指标数据统计周期，单位minute。
  --provider_type
    optional    string    query    事件目标类型/事件通道类型
  --target_id
    optional    string    query    事件目标id
```

## 请求示例

1. 执行 `hcloud EG ListSubMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ListSubMetrics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "filter": "value",
    "period": 1,
    "provider_type": "value",
    "start_time": 1,
    "subscription_id": "value",
    "target_id": "value"
  }
}
```

```bash
hcloud EG ListSubMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  result.[N].fail_num
    integer    失败数
  result.[N].retry_success_num
    integer    重试成功数
  result.[N].retry_fail_num
    integer    重试失败数
  result.[N].retry_times
    integer    重试数
  result.[N].timestamp
    integer    时间戳
  result.[N].num
    integer    调用数
  result.[N].success_num
    integer    调用成功数
  result.[N].process_time
    integer    处理时间
  result.[N].invoke_time
    integer    调用时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "fail_num": 0,
      "invoke_time": 0,
      "num": 0,
      "process_time": 0,
      "retry_fail_num": 0,
      "retry_success_num": 0,
      "retry_times": 0,
      "success_num": 0,
      "timestamp": 0
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
