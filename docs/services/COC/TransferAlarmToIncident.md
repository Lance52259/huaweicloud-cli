# TransferAlarmToIncident

批量告警转事件。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/alarm-mgmt/alarms-linked-incident`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --alarm_ids
    required    string    body    告警id，多个以”，分隔“
  --current_cloud_service_id
    required    string    body    归属应用
  --description
    required    string    body    事件描述
  --is_service_interrupt
    required    boolean    body    业务是否中断
  --level_id
    required    string    body    事件等级
  --mtm_type
    required    string    body    事件类别
  --title
    required    string    body    事件名称
  --assignee
    optional    string    body    责任人（个人）
  --assignee_role
    optional    string    body    责任人（排班角色）
  --assignee_scene
    optional    string    body    责任人（排版场景）
  --attachment
    optional    string    body    附件
  --enterprise_project_id
    optional    string    body    企业项目id
  --is_change_event
    optional    boolean    body    是否变更事件
  --mtm_region
    optional    string    body    region
  --source_id
    optional    string    body    资源id
```

## 请求示例

1. 执行 `hcloud COC TransferAlarmToIncident --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC TransferAlarmToIncident --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_ids": "value",
    "assignee": "value",
    "assignee_role": "value",
    "assignee_scene": "value",
    "attachment": "value",
    "current_cloud_service_id": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "is_change_event": true,
    "is_service_interrupt": true,
    "level_id": "value",
    "mtm_region": "value",
    "mtm_type": "value",
    "source_id": "value",
    "title": "value"
  }
}
```

```bash
hcloud COC TransferAlarmToIncident --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N]
    array<string>    返回数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
