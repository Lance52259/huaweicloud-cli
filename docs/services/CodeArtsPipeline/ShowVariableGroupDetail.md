# ShowVariableGroupDetail

查询参数组详情

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/api/pipeline/variable/group/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    参数组ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowVariableGroupDetail --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  creator_id
    string    **参数解释**：
    创建人ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  creator_name
    string    **参数解释**：
    创建人名称。
    **取值范围**：
    不涉及。
  description
    string    **参数解释**：
    参数组描述。
    **取值范围**：
    不涉及。
  domain_id
    string    **参数解释**：
    租户ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  id
    string    **参数解释**：
    参数组名称。
    **取值范围**：
    不涉及。
  name
    string    **参数解释**：
    参数组名称。
    **取值范围**：
    不涉及。
  project_id
    string    **参数解释**：
    项目名称。
    **取值范围**：
    不涉及。
  related_pipelines
    array    **参数解释**：
    关联的流水线。
    **取值范围**：
    不涉及。
  related_pipelines.id
    string    **参数解释**：
    流水线ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  related_pipelines.name
    string    **参数解释**：
    流水线名称。
    **取值范围**：
    不涉及。
  update_time
    integer    **参数解释**：
    更新时间。
    **取值范围**：
    不涉及。
  updater_id
    string    **参数解释**：
    编辑人ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  updater_name
    string    **参数解释**：
    编辑人名称。
    **取值范围**：
    不涉及。
  variables
    array    **参数解释**：
    参数列表。
    **取值范围**：
    不涉及。
  variables.description
    string    **参数解释**：
    描述。
    **取值范围**：
    不涉及。
  variables.is_secret
    boolean    **参数解释**：
    是否私密。
    **取值范围**：
    - true：是私密参数。
    - false：不是私密参数。
  variables.name
    string    **参数解释**：
    参数名称。
    **取值范围**：
    不涉及。
  variables.sequence
    integer    **参数解释**：
    参数序号。
    **取值范围**：
    不涉及。
  variables.type
    string    **参数解释**：
    参数类型。
    **取值范围**：
    不涉及。
  variables.value
    string    **参数解释**：
    参数默认值。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1718957748000,
  "creator_id": "05d8ca972f114765a8984795a8aa4d41",
  "creator_name": "north-5",
  "description": "",
  "domain_id": "4b267c81b33648d982e5c2067e4c77b9",
  "id": "e9b95653dd854146b9ff48d33c2d9d66",
  "name": 121212,
  "project_id": "e2e18230a85d4d6ab0b56cb6d2246c18",
  "related_pipelines": [
    {
      "id": "0747d5a7099e45f69dc1d099945909a9",
      "name": "cloudtest"
    }
  ],
  "update_time": 1718958969000,
  "updater_id": "05d8ca972f114765a8984795a8aa4d41",
  "updater_name": "north-5",
  "variables": [
    {
      "description": "",
      "is_secret": false,
      "name": 12,
      "sequence": 1,
      "type": "string",
      "value": 12
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
