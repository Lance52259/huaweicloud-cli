# ListFutureExecutions

未来执行的具体时间列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/schedule-task/future-executions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --
    optional    object    body    -
  --date_list
    optional    string    body    周期按月时：取值1~31及L(代表当月最后一天)，英文逗号分隔，如1,2,28,L。
  --day_interval
    optional    integer    body    周期按天时：按x天间隔执行。
  --expire_time
    optional    string    body    到期时间。
  --month_list
    optional    string    body    周期按月时：取值1~12，英文逗号分隔，如1,3,12。
  --scheduled_date
    optional    string    body    周期指定时间时：表示指定的日期，格式为yyyy-MM-dd。
  --scheduled_time
    optional    string    body    指定的执行时间点，格式为HH:mm:ss。
  --scheduled_type
    optional    string    body    执行周期类型，可选值为：
    - FIXED_TIME：指定时间。
    - DAY：按天。
    - WEEK：按周。
    - MONTH：按月。
  --time_zone
    optional    string    body    时区。
  --week_list
    optional    string    body    周期按周时：取值1~7，英文逗号分隔，如1,2,7。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListFutureExecutions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListFutureExecutions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "": "value",
    "date_list": "value",
    "day_interval": 1,
    "expire_time": "value",
    "month_list": "value",
    "scheduled_date": "value",
    "scheduled_time": "value",
    "scheduled_type": "value",
    "time_zone": "value",
    "week_list": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListFutureExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  future_executions.[N]
    array<string>    未来执行的具体时间列表。
  time_zone
    string    时区。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "future_executions": [
    "string"
  ],
  "time_zone": "Asia/Shanghai"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
