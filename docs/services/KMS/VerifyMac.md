# VerifyMac

功能介绍：校验消息验证码

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/verify-mac`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud KMS VerifyMac --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS VerifyMac --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "key_id": "value",
    "mac": "value",
    "mac_algorithm": "value",
    "message": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS VerifyMac --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
