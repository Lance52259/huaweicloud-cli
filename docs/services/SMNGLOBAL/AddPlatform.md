# AddPlatform

添加应用下平台。当前平台类型支持hms、oppo、xiaomi。当已有指定的平台时，返回status code为200，否则返回status code为201。

- 云服务：SMNGLOBAL（SMNGLOBAL）
- 接口版本：v2
- 请求方式：`POST /v2/{{domain_id}}/applications/{{application_id}}/platforms`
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

1. 执行 `hcloud SMNGLOBAL AddPlatform --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMNGLOBAL AddPlatform --skeleton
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
    "domain_id": "value"
  }
}
```

```bash
hcloud SMNGLOBAL AddPlatform --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "78af1d803e8048b187b50d59d0094e60"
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
