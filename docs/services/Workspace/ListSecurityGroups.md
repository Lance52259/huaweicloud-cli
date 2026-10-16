# ListSecurityGroups

该接口查询安全组列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/security-groups`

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
hcloud Workspace ListSecurityGroups --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_groups.[N].description
    string    安全组描述。
  security_groups.[N].name
    string    安全组名称。
  security_groups.[N].id
    string    安全组的主键。
  security_groups.[N].security_group_rules
    string    外部网关信息。
  security_groups.[N].tenant_id
    string    租户主键。
  security_groups.[N].project_id
    string    资源租户主键。
  security_groups.[N].created_at
    string    资源创建时间。
  security_groups.[N].updated_at
    string    资源更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_groups": [
    {
      "id": "0822226d-cfc3-4794-957d-e22ccf9d83c6",
      "name": "WorkspaceUserSecurityGroup"
    },
    {
      "id": "11b56ad7-3e13-499f-8abe-92b6b68fa613",
      "name": "WorkspaceManagerSecurityGroup"
    },
    {
      "id": "25f74f8a-e0e6-42a3-b192-a36a2da98c92",
      "name": "default"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
