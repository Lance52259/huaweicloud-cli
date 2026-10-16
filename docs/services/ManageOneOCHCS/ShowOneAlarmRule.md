# ShowOneAlarmRule

获取单条告警。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/v1.0/{projectId}/alarms/{alarm_id}"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/alarms/{{alarm_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_id
    required    string    path    告警规则Id。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowOneAlarmRule --cli-profile=profileName --project_id=value --alarm_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metric_alarms": [
    {
      "alarm_action_enabled": true,
      "alarm_actions": [
        {
          "notificationList": [],
          "type": "notification"
        }
      ],
      "alarm_description": "",
      "alarm_enabled": true,
      "alarm_id": "al1450321795427dR8p5mQBo",
      "alarm_level": 2,
      "alarm_name": "alarm-rp0f",
      "alarm_state": "alarm",
      "condition": {
        "comparison_operator": "\u003e=",
        "count": 1,
        "filter": "average",
        "period": 300,
        "unit": "B/s",
        "value": 6
      },
      "insufficientdata_actions": [
        {
          "notificationList": [],
          "type": "notification"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "instance_id",
            "value": "33328f02-3814-422e-b688-bfdba93d4051"
          }
        ],
        "metric_name": "network_outgoing_bytes_rate_inband",
        "namespace": "SYS.ECS"
      },
      "ok_actions": [
        {
          "notificationList": [],
          "type": "notification"
        }
      ],
      "update_time": 1450321796817
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
