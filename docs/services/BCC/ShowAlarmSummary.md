# ShowAlarmSummary

查询告警统计信息

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/alarm-summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --end_time
    optional    string    query    查询范围结束时间，例如：2025-03-21T09:31:45Z。
  --namespace
    optional    string    query    告警命名空间，取值范围：SYS.CBR,SYS.RDS,SYS.GaussDB
  --region_id
    optional    string    query    RegionID
  --start_time
    optional    string    query    查询范围起始时间，例如：2025-03-20T09:31:45Z。
  --status
    optional    string    query    告警状态，取值范围：ok,alarm,invalid
```

## 请求示例

1. 执行 `hcloud BCC ShowAlarmSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ShowAlarmSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "end_time": "value",
    "namespace": "value",
    "region_id": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud BCC ShowAlarmSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    告警总数
  statistics.[N].severity
    string    告警级别，取值范围:1,2,3,4
  statistics.[N].counts
    integer    告警数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "statistics": [
    {
      "counts": 3,
      "severity": "2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
