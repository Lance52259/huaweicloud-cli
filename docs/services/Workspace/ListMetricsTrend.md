# ListMetricsTrend

查询指标趋势。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/statistics/metrics/trend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    string    query    结束时间。
  --metric_names
    required    array<string>    query    指标名称列表。
  --start_time
    required    string    query    开始时间。
  --dim
    optional    string    query    指标维度 | 目前最大支持3个维度，必须从0开始；维度格式为dim.{i}=key,value，key的最大长度32，value的最大长度为256。 单维度：dim.0=instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d 多维度：dim.0=key,value&dim.1=key,value。
  --period
    optional    string    query    数据周期 | MIN - 分钟级 5MIN - 5分钟级 DAY - 天级数据 HOUR - 小时级数据。
```

## 请求示例

1. 执行 `hcloud Workspace ListMetricsTrend --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListMetricsTrend --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim": "value",
    "end_time": "value",
    "metric_names": [
      "value1"
    ],
    "period": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud Workspace ListMetricsTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].time
    string    时间。
  [N].metrics.[N].metric_name
    string    指标名称。
  [N].metrics.[N].metric_value
    number    指标值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "metrics": [
      {
        "metric_name": "desktop_state",
        "metric_value": 10
      }
    ],
    "time": "string"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
