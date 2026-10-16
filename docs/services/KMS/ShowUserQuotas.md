# ShowUserQuotas

- 功能介绍：查询配额，查询用户可以创建的用户主密钥配额总数及当前使用量信息。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/kms/user-quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud KMS ShowUserQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    配额类型。枚举值说明:
     - CMK，用户主密钥
     - grant_per_CMK，单个用户主密钥可创建授权数
  quotas.resources.[N].used
    integer    已使用配额数。
  quotas.resources.[N].quota
    integer    配额总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 20,
        "type": "CMK",
        "used": 20
      },
      {
        "quota": 100,
        "type": "grant_per_CMK",
        "used": 0
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
