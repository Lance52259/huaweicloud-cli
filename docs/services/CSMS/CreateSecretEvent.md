# CreateSecretEvent

创建事件，事件可配置在一个或多个凭据对象上。当事件为启用状态且包含的基础事件类型在凭据对象上触发时，云服务会将对应的事件通知发送至事件指定的通知主题上。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/csms/events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_types.[N]
    required    array<string>    body    基础事件类型。
  --name
    required    string    body    新创建事件通知的名称。
    
    约束：取值范围为1到64个字符，满足正则匹配“^[a-zA-Z0-9_-]{1,64}$”。
  --notification.target_id
    required    string    body    事件通知的对象ID。
  --notification.target_name
    required    string    body    事件通知的对象名称。
  --notification.target_type
    required    string    body    事件通知的对象类型。
  --state
    required    string    body    控制事件是否生效，只有启用状态才能触发包含的基础事件类型
    
    ENABLED：启用
    DISABLED：禁用
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSMS CreateSecretEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS CreateSecretEvent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "event_types": [
      {}
    ],
    "name": "demo",
    "notification": {
      "target_id": "urn:smn:cn-north-4:dc3b7c85759141accc0f2068:test-poc",
      "target_name": "test-poc",
      "target_type": "SMN"
    },
    "state": "ENABLED"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSMS CreateSecretEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  event.name
    string    事件通知名称。
  event.event_id
    string    事件通知的资源标识符。
  event.event_types.[N]
    array<string>    本次事件通知的基础事件列表，基础事件类型如下。
    
    SECRET_VERSION_CREATED：版本创建
    SECRET_VERSION_EXPIRED：版本过期
    SECRET_ROTATED：凭据轮转
    SECRET_DELETED：凭据删除
    
    列表包含的基础事件类型不能重复。
  event.state
    string    事件通知状态，取值如下。
    
    ENABLED：表示启用状态
    DISABLED：表示禁用状态
  event.create_time
    integer    事件通知创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  event.update_time
    integer    事件通知上次更新时间，时间戳，即从1970年1月1日至该时间的总秒数。
  event.notification.target_type
    string    事件通知的对象类型。
  event.notification.target_id
    string    事件通知的对象ID。
  event.notification.target_name
    string    事件通知的对象名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "event": {
    "create_time": 1581507580000,
    "event_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
    "event_types": [
      "SECRET_VERSION_CREATED",
      "SECRET_VERSION_EXPIRED"
    ],
    "name": "event-test",
    "notification": {
      "target_id": "urn:smn:cn-north-4:SecertExpirationTest",
      "target_name": "SecertExpirationNotificationTest",
      "target_type": "SMN"
    },
    "state": "ENABLED",
    "update_time": 1581507580000
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 502）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 504）

```json
{
  "error": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
