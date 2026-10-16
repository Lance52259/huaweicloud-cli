# PublishApplicationMessage

发布应用下消息。

- 云服务：SMNGLOBAL（SMNGLOBAL）
- 接口版本：v2
- 请求方式：`POST /v2/{{domain_id}}/applications/{{application_id}}/publish`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SMNGLOBAL PublishApplicationMessage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMNGLOBAL PublishApplicationMessage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "hms": {
      "device_id_list": [
        {}
      ]
    },
    "message": "value",
    "oppo": {
      "registration_id": [
        {}
      ]
    },
    "subject": "value",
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

```bash
hcloud SMNGLOBAL PublishApplicationMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
