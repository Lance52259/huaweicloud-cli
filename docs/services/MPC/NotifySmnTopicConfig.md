# NotifySmnTopicConfig

配置转码服务端事件通知。

- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/notification`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud MPC NotifySmnTopicConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC NotifySmnTopicConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC NotifySmnTopicConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
