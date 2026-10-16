# UpdateMqsInstanceTopic

修改Topic。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ROMA UpdateMqsInstanceTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateMqsInstanceTopic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "topics": [
      {
        "description": "value",
        "name": "value",
        "retention_time": 1,
        "sensitive_word": "value",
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

```bash
hcloud ROMA UpdateMqsInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
