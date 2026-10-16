# AssociateAlias

关联别名。
你可以将别名从原密钥关联到另一个新的密钥

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/alias/associate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alias
    required    string    body    待关联别名
  --target_key_id
    required    string    body    待关联的密钥ID
```

## 请求示例

```bash
hcloud KMS AssociateAlias --cli-profile=profileName --project_id=value --alias=value --target_key_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_id
    string    账号ID
  key_id
    string    密钥ID
  alias
    string    别名
  alias_urn
    string    别名资源定位符
  create_time
    string    创建时间
  update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alias": "kms-1234",
  "alias_urn": "kms:cn-north-7:3bab8e245e854f68af5967c00dd43127:alias:kms-1234",
  "create_time": "2024-04-01T00:00:00Z",
  "domain_id": "3bab8e245e854f68af5967c00dd43127",
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "update_time": "2024-04-01T00:00:00Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
