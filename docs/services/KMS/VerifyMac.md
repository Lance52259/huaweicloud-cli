# VerifyMac

功能介绍：校验消息验证码

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/verify-mac`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    body    密钥ID
  --mac
    required    string    body    待校验的消息验证码
  --mac_algorithm
    required    string    body    Mac算法，HMAC_SM3只有中国区支持。枚举如下：
    - HMAC_SHA_256
    - HMAC_SHA_384
    - HMAC_SHA_512
    - HMAC_SM3
  --message
    required    string    body    待处理消息。原消息最小长度1、最大长度4096。请将原消息转为Base64格式后传入
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KMS VerifyMac --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS VerifyMac --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "key_id": "string",
    "mac": "string",
    "mac_algorithm": "HMAC_SHA_256",
    "message": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KMS VerifyMac --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID
  mac_algorithm
    string    MAC算法
  mac_valid
    boolean    消息验证码校验结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_id": "826314dd-1b5b-4037-b976-5f9b7a17df46",
  "mac_algorithm": "HMAC_SHA_256",
  "mac_valid": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
