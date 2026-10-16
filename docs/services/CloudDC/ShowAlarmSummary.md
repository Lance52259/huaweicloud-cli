# ShowAlarmSummary

该 API 用于查询服务器告警概览

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/physicalservers/alarms/summary`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CloudDC ShowAlarmSummary --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_levels.[N].alarm_level
    integer    告警级别
  alarm_levels.[N].alarm_number
    integer    告警数量
  alarm_devices.[N].alarm_device
    string    告警硬件
  alarm_devices.[N].alarm_number
    integer    告警数量
  alarm_hosts.[N].resource_name
    string    资源名称
  alarm_hosts.[N].resource_id
    string    资源id
  alarm_hosts.[N].alarm_infos.[N].alarm_device
    string    告警设备
  alarm_hosts.[N].alarm_infos.[N].alarm_number
    integer    告警数量
  alarm_hosts.[N].alarm_infos.[N].alarm_duration
    integer    告警时间
  alarm_groups.[N].label
    string    标签
  alarm_groups.[N].alarm_devices.[N].alarm_device
    string    告警硬件
  alarm_groups.[N].alarm_devices.[N].alarm_number
    integer    告警数量
  alarm_groups.[N].sns.[N]
    array<string>    sn
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_devices": [
    {
      "alarm_device": "string",
      "alarm_number": 0
    }
  ],
  "alarm_groups": [
    {
      "alarm_devices": [
        {
          "alarm_device": "string",
          "alarm_number": 0
        }
      ],
      "label": "string",
      "sns": [
        "string"
      ]
    }
  ],
  "alarm_hosts": [
    {
      "alarm_infos": [
        {
          "alarm_device": "string",
          "alarm_duration": 0,
          "alarm_number": 0
        }
      ],
      "resource_id": "string",
      "resource_name": "string"
    }
  ],
  "alarm_levels": [
    {
      "alarm_level": 0,
      "alarm_number": 0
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
