# ListFutureExecutions

未来执行的具体时间列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/schedule-task/future-executions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ListFutureExecutions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListFutureExecutions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "": "value",
    "date_list": "1,2,28,L",
    "day_interval": 1,
    "expire_time": "2022-03-07T10:40:43.858Z",
    "month_list": "1,3,12",
    "scheduled_date": "2022-12-23",
    "scheduled_time": "09:00:00",
    "scheduled_type": "FIXED_TIME",
    "time_zone": "Asia/Shanghai",
    "week_list": "1,2,7"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ListFutureExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
