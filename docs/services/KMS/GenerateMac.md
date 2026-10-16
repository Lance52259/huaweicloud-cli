# GenerateMac

功能介绍：生成消息验证码

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/generate-mac`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    body    密钥ID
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

```bash
hcloud KMS GenerateMac --cli-profile=profileName --project_id=value --key_id=value --mac_algorithm=value --message=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID
  mac_algorithm
    string    Mac算法
  mac
    string    生成的消息验证码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_id": "826314dd-1b5b-4037-b976-5f9b7a17df46",
  "mac": "9d266415acf82985bb44daf4990604f1931384c88fd21ef32b202396755dcfd7",
  "mac_algorithm": "HMAC_SHA_256"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
