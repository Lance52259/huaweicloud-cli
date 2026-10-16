# UpdatePrimaryRegion

修改密钥所属的主区域。修改后当前区域会变为副本区域。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/kms/keys/{{key_id}}/update-primary-region`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    path    待更新的密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --key_id
    required    string    body    待复制的密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --primary_region
    required    string    body    指定密钥所属新的主区域的区域编码。如cn-north-4。
```

## 请求示例

```bash
hcloud KMS UpdatePrimaryRegion --cli-profile=profileName --project_id=value --key_id=value --key_id=value --primary_region=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  primary_region
    string    密钥所在主区域编码。如cn-north-4。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "primary_region": "cn-north-4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
