# CheckDomainVerification

域名归属权认证，确保创建的域名对应的主域名有归属权。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/domain/verification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必填，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必填，请求的发生时间。
  --domain
    required    string    body    直播域名
  --verify_type
    required    string    body    验证方式，DNS：DNS解析验证；FILE：文件验证
```

## 请求示例

1. 执行 `hcloud Live CheckDomainVerification/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CheckDomainVerification/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain": "value",
    "verify_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live CheckDomainVerification/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain
    string    主域名
  verify_content
    string    校验值，解析值或者文件内容
  verify_result
    boolean    验证结果，true为验证成功确认归属，false为归属情况未确认
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain": "example.com",
  "verify_content": "liveauth_35437cc60f99bc14d6f51528a5496b9d96582828bd506ba74785fdea90c094b2",
  "verify_result": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
