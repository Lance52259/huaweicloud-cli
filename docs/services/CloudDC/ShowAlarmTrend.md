# ShowAlarmTrend

该 API 用于查询服务器概览、服务器开机状态和服务器运行状态

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/physicalservers/alarms/trend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --from
    required    string    query    查询开始时间戳，单位秒，from 必须小于 to
  --to
    required    string    query    查询结束时间戳，单位秒，from 必须小于 to
```

## 请求示例

```bash
hcloud CloudDC ShowAlarmTrend --cli-profile=profileName --project_id=value --from=value --to=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fault_hosts.[N].fault_date
    string    告警时间
  fault_hosts.[N].new_fault_host
    integer    新增故障机器数
  fault_hosts.[N].fault_host.[N]
    array<string>    故障机器SN
  alarm_daily_new_trends.[N].alarm_date
    string    告警时间
  alarm_daily_new_trends.[N].alarm_devices.[N].alarm_device
    string    告警硬件
  alarm_daily_new_trends.[N].alarm_devices.[N].alarm_number
    integer    告警数量
  alarm_daily_new_trends.[N].alarm_levels.[N].alarm_level
    integer    告警级别
  alarm_daily_new_trends.[N].alarm_levels.[N].alarm_number
    integer    告警数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_daily_new_trends": [
    {
      "alarm_date": "string",
      "alarm_devices": [
        {
          "alarm_device": "string",
          "alarm_number": 0
        }
      ],
      "alarm_levels": [
        {
          "alarm_level": 0,
          "alarm_number": 0
        }
      ]
    }
  ],
  "fault_hosts": [
    {
      "fault_date": "string",
      "fault_host": [
        "string"
      ],
      "new_fault_host": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
