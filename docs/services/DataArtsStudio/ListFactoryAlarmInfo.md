# ListFactoryAlarmInfo

此接口可以查询指定时间段内的告警通知记录。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/alarm-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间ID
  --end_time
    optional    integer    query    告警的最后时间，默认为当前时间，13位时间戳
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数。默认值10
  --offset
    optional    integer    query    分页的起始页，默认值为0。取值范围大于等于0。
  --start_time
    optional    integer    query    告警的开始时间，默认当前时间的前一个小时，13位时间戳
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListFactoryAlarmInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListFactoryAlarmInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryAlarmInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_info.[N].alarm_time
    integer    告警通知时间
  alarm_info.[N].job_name
    string    作业名称
  alarm_info.[N].schedule_type
    integer    作业实例调度方式，取值范围：0 正常调度，2手工调度，5补数据，6子作业调度，7单次调度
  alarm_info.[N].send_msg
    string    发送信息
  alarm_info.[N].plan_time
    integer    计划时间
  alarm_info.[N].remind_type
    integer    告警通知类型，取值范围：0 运行成功，1 运行异常/失败， 12 未完成，13 运行取消
  alarm_info.[N].send_status
    integer    发送状态，取值范围：0 发送成功，1：发送失败
  alarm_info.[N].job_id
    integer    作业ID
  total
    integer    通知记录数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_info": [
    "string"
  ],
  "total": 20
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.0810",
  "error_msg": "Task does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
