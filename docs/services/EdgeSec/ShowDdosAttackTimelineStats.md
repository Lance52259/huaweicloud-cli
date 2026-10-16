# ShowDdosAttackTimelineStats

查询DDoS攻击统计时间线数据

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/stat/ddos-attack-timelines`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    required    integer    query    结束时间
  --group_by
    required    string    query    bw对应（max_bps、avg_bps）,pps对应（max_pps、avg_pps）
  --start_time
    required    integer    query    开始时间
  --stat_type
    required    string    query    安全统计指标类型，目前支持bw、pps
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id，默认为0
```

## 请求示例

1. 执行 `hcloud EdgeSec ShowDdosAttackTimelineStats --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowDdosAttackTimelineStats --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "end_time": 1,
    "enterprise_project_id": "value",
    "group_by": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

```bash
hcloud EdgeSec ShowDdosAttackTimelineStats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_by
    string    分组类型
  interval
    integer    时间粒度(单位：秒)
  stat_type
    string    指标类型
  values
    array    值数组
  values.key
    integer    时间戳，按时间粒度向左对齐。例如时间粒度为5分钟级，统计[19:10,19:15)，则该时间戳为19:10时刻时间
  values.value
    integer    攻击请求数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_by": "string",
  "interval": 0,
  "stat_type": "string",
  "values": [
    {
      "key": 0,
      "value": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
