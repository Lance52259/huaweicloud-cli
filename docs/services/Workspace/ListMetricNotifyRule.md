# ListMetricNotifyRule

查询对应指标的通知规则;。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/statistics/notify-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次查询的大小[1-100],默认值10。
  --metric_name
    optional    string    query    指标名称(精确匹配)。
  --offset
    optional    integer    query    查询的偏移量,默认值0。
  --rule_id
    optional    string    query    通知规则ID。
```

## 请求示例

1. 执行 `hcloud Workspace ListMetricNotifyRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListMetricNotifyRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "metric_name": "value",
    "offset": 1,
    "rule_id": "value"
  }
}
```

```bash
hcloud Workspace ListMetricNotifyRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].rule_id
    string    规则ID。
  items.[N].metric_name
    string    统计指标名称，目前仅支持固定值：desktop_idle_duration
    * `desktop_idle_duration` -  桌面空闲时长
  items.[N].threshold
    integer    统计持续周期(天)。
  items.[N].comparison_operator
    string    统计指标对应的统计值和threshold进行比较的条件
    * `>=` -  统计指标大于等于threshold时触发
    * `>` -   统计指标大于threshold时触发
    * `=` -  统计指标等于threshold时触发
    * `<=` -  统计指标小于等于threshold时触发
    * `<` -  统计指标小于threshold时触发
  items.[N].interval
    integer    触发通知后；下次通知的间隔时间;默认每天一次
  items.[N].enable
    boolean    启禁用规则 true:启用 false:禁用。
  items.[N].notify_object
    string    通知对象;smn的主题urn。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "comparison_operator": "",
      "enable": true,
      "interval": 1,
      "metric_name": "desktop_idle_duration",
      "notify_object": "urn:smn:REGION_ID:XXX-XXX-XXX:topicName",
      "rule_id": "xxxx-xxxx-xxxx",
      "threshold": 30
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
