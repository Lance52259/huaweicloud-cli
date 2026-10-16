# CancelSelfGrant

- 功能介绍：退役授权，表示被授权用户不再具有授权密钥的操作权。
  例如：用户A授权用户B可以操作密钥A/key，同时授权用户C可以撤销该授权，
  那么用户A、B、C均可退役该授权，退役授权后，用户B不再可以使用A/key。
- 须知：
     可执行退役授权的主体包括：
   - 创建授权的用户；
   - 授权中retiring_principal指向的用户；
   - 当授权的操作列表中包含retire-grant时，grantee_principal指向的用户。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/retire-grant`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --grant_id
    required    string    body    授权ID，64字节，满足正则匹配“^[A-Fa-f0-9]{64}$”。
    例如：7c9a3286af4fcca5f0a385ad13e1d21a50e27b6dbcab50f37f30f93b8939827d
  --key_id
    required    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

```bash
hcloud KMS CancelSelfGrant --cli-profile=profileName --project_id=value --grant_id=value --key_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
