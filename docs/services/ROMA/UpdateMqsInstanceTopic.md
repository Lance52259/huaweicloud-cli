# UpdateMqsInstanceTopic

修改Topic。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --topics.[N].name
    required    string    body    topic名称。
  --topics.[N].description
    optional    string    body    描述。
  --topics.[N].retention_time
    optional    integer    body    消息老化时间。默认值为72。取值范围1~720，单位小时。
  --topics.[N].sensitive_word
    optional    string    body    敏感字段。
  --topics.[N].sync_message_flush
    optional    boolean    body    是否使用同步落盘。
  --topics.[N].sync_replication
    optional    boolean    body    是否开启同步复制。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA UpdateMqsInstanceTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateMqsInstanceTopic --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "topics": [
      {
        "description": "string",
        "name": "string",
        "retention_time": 0,
        "sensitive_word": "string",
        "sync_message_flush": true,
        "sync_replication": true
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA UpdateMqsInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
