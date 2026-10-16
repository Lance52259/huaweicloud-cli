# ListAgencyInfos

查询委托权限详情

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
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
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --agency_name
    required    string    path    **参数解释**:
    委托名称
    **约束限制**:
    不涉及。
    **取值范围**:
    RDSAccessProjectResource
    **默认取值**:
    RDSAccessProjectResource
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListAgencyInfos --cli-profile=profileName --project_id=value --agency_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    **参数解释**:
    委托名称。
    **取值范围**:
    不涉及。
  is_existed
    boolean    **参数解释**:
    委托是否存在。
    **取值范围**:
    true、false
  roles.[N].name
    string    **参数解释**:
    策略名称。
    **取值范围**:
    不涉及。
  roles.[N].description
    string    **参数解释**:
    策略描述。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_existed": true,
  "name": "RDSAccessProjectResource",
  "roles": [
    {
      "description": "策略描述1",
      "name": "RDSManager"
    },
    {
      "description": "策略描述2",
      "name": "Tenant Administrator"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
