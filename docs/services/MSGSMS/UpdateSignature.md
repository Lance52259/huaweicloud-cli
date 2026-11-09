# UpdateSignature

该接口用于用户更新签名信息，目前仅支持审核不通过的短信签名重新修改。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/msgsms/signatures/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    签名ID
  --app_id
    required    string    body    应用主键ID
  --is_involved_third
    required    string    body    是否涉及第三方权益
    1. Yes: 是
    2. No:
  --signature_name
    required    string    body    签名名称
  --signature_source
    required    integer    body    签名来源。支持枚举值：
    1. 0：企事业单位的全称或简称
    2. 1：工信部备案网站的全称或简称
    3. 2： APP应用的全称或简称
    4. 3：公众号或小程序的全称或简称
    5. 4：电商平台店铺名的全称或简称
    6. 5：商标名的全称或简称
  --signature_type
    required    string    body    签名类型。支持枚举值：
    1. VERIFY_CODE_TYPE: 验证码类
    2. PROMOTION_TYPE: 推广类
    3. NOTIFY_TYPE: 通知类
  --apply_desc
    optional    string    body    申请说明
  --file_id
    optional    string    body    营业执照文件ID
  --power_attorney_fileid
    optional    string    body    授权委托书文件ID
  --qualification_id
    optional    string    body    资质ID ，当前考虑存量应用的接口兼容性，代码未做强制校验，但创建签名时请务必携带资质ID，否则会导致资质审核失败
  --source_title_content
    optional    string    body    签名来源标题内容
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MSGSMS UpdateSignature --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSGSMS UpdateSignature --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "9e61f59c-1a6b-4ee5-9651-5bca450694b3",
    "apply_desc": "test",
    "file_id": "057a76ab-1390-4268-9463-73db98cdc2e1",
    "is_involved_third": "No",
    "power_attorney_fileid": "057a76ab-1390-4268-9463-73db98cdc2e2",
    "qualification_id": "string",
    "signature_name": "auto_test789",
    "signature_source": 0,
    "signature_type": "NOTIFY_TYPE",
    "source_title_content": "string"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MSGSMS UpdateSignature --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    签名主键ID
  signature_id
    string    签名ID
  signature_name
    string    签名名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
