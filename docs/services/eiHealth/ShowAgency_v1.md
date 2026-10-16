# ShowAgency

获取业务委托。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/agencies`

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
hcloud eiHealth ShowAgency/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  existing_agencies.[N].id
    string    委托ID。
  existing_agencies.[N].name
    string    委托名。
  existing_agencies.[N].trust_domain_name
    string    被委托方账号名。
  existing_agencies.[N].description
    string    委托描述。
  existing_agencies.[N].roles.[N].id
    string    权限ID。
  existing_agencies.[N].roles.[N].display_name
    string    权限显示名称。
  existing_agencies.[N].roles.[N].type
    string    权限类型：AX为全局级角色，XA为项目级角色。
  existing_agencies.[N].roles.[N].description
    string    权限描述。
  existing_agencies.[N].roles.[N].actions.[N]
    array<string>    授权项，指对资源的具体操作权限。
  wanted_agencies.[N].id
    string    委托ID。
  wanted_agencies.[N].name
    string    委托名。
  wanted_agencies.[N].trust_domain_name
    string    被委托方账号名。
  wanted_agencies.[N].description
    string    委托描述。
  wanted_agencies.[N].roles.[N].id
    string    权限ID。
  wanted_agencies.[N].roles.[N].display_name
    string    权限显示名称。
  wanted_agencies.[N].roles.[N].type
    string    权限类型：AX为全局级角色，XA为项目级角色。
  wanted_agencies.[N].roles.[N].description
    string    权限描述。
  wanted_agencies.[N].roles.[N].actions.[N]
    array<string>    授权项，指对资源的具体操作权限。
  redundant_agencies.[N].id
    string    委托ID。
  redundant_agencies.[N].name
    string    委托名。
  redundant_agencies.[N].trust_domain_name
    string    被委托方账号名。
  redundant_agencies.[N].description
    string    委托描述。
  redundant_agencies.[N].roles.[N].id
    string    权限ID。
  redundant_agencies.[N].roles.[N].display_name
    string    权限显示名称。
  redundant_agencies.[N].roles.[N].type
    string    权限类型：AX为全局级角色，XA为项目级角色。
  redundant_agencies.[N].roles.[N].description
    string    权限描述。
  redundant_agencies.[N].roles.[N].actions.[N]
    array<string>    授权项，指对资源的具体操作权限。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "existing_agencies": [
    {
      "description": "description",
      "id": "id",
      "name": "agency-name",
      "roles": [
        {
          "actions": [
            [
              "css:cluster:get",
              "css:cluster:list"
            ]
          ],
          "description": "description",
          "display_name": "role-name",
          "id": "id",
          "type": "XA"
        }
      ],
      "trust_domain_name": "op_svc_eihealth"
    }
  ],
  "redundant_agencies": [],
  "wanted_agencies": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
