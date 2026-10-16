# NotifySmnTopicConfig

配置转码服务端事件通知。

- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/notification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --notifications.[N].event_name
    optional    string    body    消息事件的名称.
  --notifications.[N].msg_type
    optional    integer    body    订阅消息类型.
  --notifications.[N].status
    optional    string    body    事件通知模板选中状态
  --notifications.[N].topic
    optional    string    body    事件通知主题的URN.
```

## 请求示例

1. 执行 `hcloud MPC NotifySmnTopicConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC NotifySmnTopicConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "notifications": [
      {
        "event_name": "value",
        "msg_type": 1,
        "status": "value",
        "topic": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC NotifySmnTopicConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
