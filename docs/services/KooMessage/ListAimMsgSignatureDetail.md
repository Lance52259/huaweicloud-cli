# ListAimMsgSignatureDetail

该接口用于用户获取已创建的短信签名详情。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/sms/signatures/{{signature_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --signature_id
    required    string    path    签名ID。
```

## 请求示例

```bash
hcloud KooMessage ListAimMsgSignatureDetail --cli-profile=profileName --signature_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  signature_name
    string    签名名称。
  signature_id
    string    签名ID。
  signature_type
    string    签名类型。
  app_name
    string    应用名称。
  app_id
    string    应用ID。
  apply_desc
    string    申请说明。
  channel_num
    string    国内短信通道号，仅当签名审核成功，运营人员配置完成后返回。
  file_id
    string    营业执照文件ID。
  status
    string    状态。
  signature_source
    integer    签名来源。
  is_involved_third
    string    是否涉及第三方权益。
  power_attorney_file_id
    string    授权委托书文件ID。
  urge_status
    string    催审状态。
  urge_time
    string    催审时间。
  urge_desc
    string    催审描述。
  review_desc
    string    审核意见。
  source_title_content
    string    标题内容。
  create_time
    string    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "2353cb25-c169-4e20-adcf-3****b4e0f9e",
  "app_name": "Huawei_12688",
  "apply_desc": "203测试",
  "channel_num": "882308042****",
  "create_time": "2023-08-07T02:28:45",
  "file_id": "c2d3613c-2864-48ce-8de6-db****23ad32",
  "is_involved_third": "no",
  "power_attorney_file_id": null,
  "review_desc": null,
  "signature_id": "6a7aba12-ad82-4c53-986e-9b******0c87",
  "signature_name": "签名创建测试5555",
  "signature_source": 0,
  "signature_type": "PROMOTION_TYPE",
  "source_title_content": "",
  "status": "PENDING_REVIEW",
  "urge_desc": null,
  "urge_status": null,
  "urge_time": null
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
