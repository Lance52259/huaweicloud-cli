# ShowAgencyPolicy

查询可收缩委托策略

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/agency/{{agency_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --agency_name
    required    string    path    委托名称。目前仅支持RDSAccessProjectResource。
```

## 请求示例

```bash
hcloud RDS ShowAgencyPolicy --cli-profile=profileName --project_id=value --agency_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_existed
    boolean    委托是否存在。
  name
    string    委托名称。
  roles
    array    委托角色列表。
  roles.description
    string    角色描述。
  roles.name
    string    角色名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_existed": true,
  "name": "RDSAccessProjectResource",
  "roles": [
    {
      "description": "Agency permissions for DBS Service.",
      "name": "DBS AgencyPolicy"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
