# PublishApplicationMessage

发布应用下消息。

- 云服务：SMNGLOBAL（SMNGLOBAL）
- 接口版本：v2
- 请求方式：`POST /v2/{{domain_id}}/applications/{{application_id}}/publish`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --application_id
    required    string    path    应用的唯一标识ID。
  --domain_id
    required    string    path    租户账号ID。
  --message
    required    string    body    消息内容。
  --subject
    required    string    body    消息标题。
  --hms.device_id_list.[N]
    optional    array<string>    body    推送消息的华为终端token列表。用户在终端APP开发中集成HMS Core的SDK之后，通过实现SDK提供的	
    getToken(String appId, String scope)方法获取该设备上APP的token信息。
  --oppo.registration_id.[N]
    optional    array<string>    body    推送消息的OPPO终端设备ID列表。
  --xiaomi.registration_id.[N]
    optional    array<string>    body    推送消息的OPPO终端设备ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMNGLOBAL PublishApplicationMessage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMNGLOBAL PublishApplicationMessage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "hms": {
      "device_id_list": [
        {}
      ]
    },
    "message": "smn message content",
    "oppo": {
      "registration_id": [
        {}
      ]
    },
    "subject": "smn_msg_subject",
    "xiaomi": {
      "registration_id": [
        {}
      ]
    }
  },
  "path": {
    "application_id": "value",
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMNGLOBAL PublishApplicationMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "5fc195bdc95044ff8db540ad32e51805"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
