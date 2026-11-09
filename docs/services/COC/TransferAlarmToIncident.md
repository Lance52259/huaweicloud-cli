# TransferAlarmToIncident

批量告警转事件。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/alarm-mgmt/alarms-linked-incident`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud COC TransferAlarmToIncident --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC TransferAlarmToIncident --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm_ids": "告警id，多个以”，”分隔",
    "assignee": "string",
    "assignee_role": "string",
    "assignee_scene": "string",
    "attachment": "string",
    "current_cloud_service_id": "string",
    "description": "string",
    "enterprise_project_id": "string",
    "is_change_event": true,
    "is_service_interrupt": true,
    "level_id": "string",
    "mtm_region": "string",
    "mtm_type": "string",
    "source_id": "string",
    "title": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC TransferAlarmToIncident --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
