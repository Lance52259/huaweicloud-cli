# UpdateAimMsgSignature

该接口用于用户更新短信签名信息，目前仅支持审核不通过的短信签名重新修改。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`PUT /v1/sms/signatures/{{signature_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --signature_id
    required    string    path    签名ID。
  --app_id
    required    string    body    短信应用ID。
  --file_id
    required    string    body    营业执照文件ID。调用上传申请文件接口获取。
  --is_involved_third
    required    string    body    是否涉及第三方权益。若为yes，则还需要传入授权委托书。yes：涉及，no：不涉及。
  --signature_name
    required    string    body    签名名称。
  --signature_source
    required    integer    body    签名来源。0：企事业单位的全称或简称，1：工信部备案网站的全称或简称，2：APP应用的全称或简称，3：公众号或小程序的全称或简称，4：电商平台店铺名的全称或简称，5：商标名的全称或简称。
  --signature_type
    required    string    body    签名类型。PROMOTION_TYPE：营销类，NOTIFY_TYPE：通知类。
  --apply_desc
    optional    string    body    申请说明。
  --power_attorney_file_id
    optional    string    body    授权委托书文件ID。调用上传申请文件接口获取。
  --source_title_content
    optional    string    body    签名来源标题内容，填写内容需和签名来源对应，具体如下。
    - 网站域名：仅当“签名来源”为“工信部备案网站的全称或简称”时，需要输入工信部备案网站域名，如huawei.com。
    - APP应用下载地址：仅当“签名来源”为“APP应用的全称或简称”时，需要填写。
    - 公众号或者小程序的全称：仅当“签名来源”为“公众号或小程序的全称或简称”时，需要填写。
    - 电商平台店铺地址：仅当“签名来源”为“电商平台店铺名的全称或简称”时，需要填写。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage UpdateAimMsgSignature --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage UpdateAimMsgSignature --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "81a72bf6-8555-4bd3-87c3-40faf821e36b",
    "apply_desc": "string",
    "file_id": "xxxxxxxx-c074-4a0b-8184-c29c4394f1eb",
    "is_involved_third": "no",
    "power_attorney_file_id": "string",
    "signature_name": "新应用SKU签名",
    "signature_source": 0,
    "signature_type": "NOTIFY_TYPE",
    "source_title_content": "string"
  },
  "path": {
    "signature_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage UpdateAimMsgSignature --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  signature_id
    string    签名ID。
  signature_name
    string    签名名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "signature_id": "dcd40c76-e72c-4f94-b677-******bbb69",
  "signature_name": "API创建测试签名"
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
