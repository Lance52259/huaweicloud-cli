# CreateNotification

该接口用于创建指定实例下对应的应用下的设备操作，订阅到指定的topic

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/link/instances/{{instance_id}}/notifications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --app_id
    required    string    body    通知归属的应用ID
  --status
    required    integer    body    启停状态 0-启用 1-停用
  --topic
    required    string    body    通知发送的主题名，该主题需要在MQS存在
  --type
    required    integer    body    通知类型 0-设备上线通知 1-设备下线通知 2-设备添加通知 3-设备删除通知 4-设备变更通知
```

## 请求示例

1. 执行 `hcloud ROMA CreateNotification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateNotification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_id": "value",
    "status": 1,
    "topic": "value",
    "type": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA CreateNotification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  notification_id
    integer    订阅ID
  type
    integer    订阅类型, 0:设备上线通知类型, 1:设备下线通知类型, 2:设备添加通知类型, 3:设备删除通知类型, 4:设备变更通知类型
  status
    integer    订阅管理状态，0：启用，1：停用
  topic
    string    订阅的topic名称
  instance_id
    string    实例ID
  app_id
    string    应用ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID 1 is correct.",
  "requestId": "624c8be1-39b6-47b7-941d-c159aced368a-1619602544650-cnnorth7a-P-romalink-service01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
