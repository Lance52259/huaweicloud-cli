# UpdatePlatform

更新平台信息。

- 云服务：SMNGLOBAL（SMNGLOBAL）
- 接口版本：v2
- 请求方式：`PUT /v2/{{domain_id}}/applications/{{application_id}}/platforms/{{platform_name}}`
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
  --platform_name
    required    string    path    平台名称。当前仅支持填入hms、oppo、xiaomi。
  --hms.client_id
    optional    string    body    hms平台的鉴权字段。取值为HMS平台上OAuth 2.0客户端ID（凭据）中的Client ID。
  --hms.client_secret
    optional    string    body    hms平台的鉴权字段。取值为HMS平台上OAuth 2.0客户端ID（凭据）的Client Secret值。
  --oppo.app_key
    optional    string    body    oppo平台的鉴权字段。该字段为OPPO PUSH发放给合法应用的AppKey。
  --oppo.master_secret
    optional    string    body    oppo平台的鉴权字段。注册应用时OPPO PUSH发放的服务端密钥，与AppKey对应
  --xiaomi.app_secret
    optional    string    body    小米平台的鉴权字段。该字段为从开发者网站申请得到。
```

## 请求示例

1. 执行 `hcloud SMNGLOBAL UpdatePlatform --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMNGLOBAL UpdatePlatform --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "hms": {
      "client_id": "value",
      "client_secret": "value"
    },
    "oppo": {
      "app_key": "value",
      "master_secret": "value"
    },
    "xiaomi": {
      "app_secret": "value"
    }
  },
  "path": {
    "application_id": "value",
    "domain_id": "value",
    "platform_name": "value"
  }
}
```

```bash
hcloud SMNGLOBAL UpdatePlatform --cli-profile=profileName --cli-jsonInput=request.json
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
  "request_id": "02e0952a37c44cbf9ce7db43d22f0ac8"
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
