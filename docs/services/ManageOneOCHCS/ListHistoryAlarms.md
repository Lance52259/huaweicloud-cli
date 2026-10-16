# ListHistoryAlarms

获取历史告警。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/v1.0/{projectId}/alarm-histories"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/alarm-histories`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_id
    optional    string    query    告警规则Id。
  --alarm_name
    optional    string    query    告警规则名称。
  --alarm_status
    optional    string    query    告警规则状态。
  --from
    optional    integer    query    查询数据起始时间。UNIX时间戳，单位毫秒。
  --group_id
    optional    string    query    当前资源所在分组Id。
  --limit
    optional    integer    query    单页的条目数。
  --namespace
    optional    string    query    命名空间。
  --start
    optional    integer    query    分页起始值
  --to
    optional    integer    query    查询数据截止时间UNIX时间戳，单位毫秒。from必须小于to。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListHistoryAlarms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListHistoryAlarms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_id": "value",
    "alarm_name": "value",
    "alarm_status": "value",
    "from": 1,
    "group_id": "value",
    "limit": 1,
    "namespace": "value",
    "start": 1,
    "to": 1
  }
}
```

```bash
hcloud ManageOneOCHCS ListHistoryAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_histories": [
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
      "alarm_name": "alarm-rp0f",
      "alarm_status": "alarm",
      "condition": {
        "comparison_operator": "\u003e=",
        "count": 1,
        "filter": "average",
        "period": 300,
        "unit": "B/s",
        "value": 6
      },
      "datapoints": [
        {
          "time": 1450234800000,
          "value": 0.52
        }
      ],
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
      "trigger_time": 1450321796817
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
