# ShowIpdIssueRelationsConfigByProject

查询项目下工作项类型的关联关系配置

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v2/ipdprojectservice/projects/{{project_id}}/issue-relation-config`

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
hcloud ProjectMan ShowIpdIssueRelationsConfigByProject --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    success：响应成功。
    error：响应失败
  message
    string    **参数解释**：
    信息。
    **取值范围**：
    不涉及
  result.relations.{*}.[N].type
    string    **参数解释**：
    关系code。
    **取值范围**：
    不涉及。
  result.relations.{*}.[N].categories.[N]
    array<string>    **参数解释**：
    关联的工作项code列表。
    **取值范围**：
    不涉及。
  result.relations.{*}.[N].link_field_code
    string    **参数解释**：
    工作流场景使用，前置校验中的关联关系校验字段。
    **取值范围**：
    不涉及。
  result.relations.{*}.[N].relation_name
    string    **参数解释**：
    关系名称，在工作项详情关联项下左侧显示。
    **取值范围**：
    不涉及。
  result.relations.{*}.[N].description
    string    **参数解释**：
    关系描述。
    **取值范围**：
    不涉及。
  result.relations.{*}.[N].display_scope
    string    **参数解释**：
    展示范围。
    **取值范围**：
    不涉及。
  result.relations.{*}.[N].actions.[N].action
    string    **参数解释**：
    关联行为code。
    **取值范围**：
    不涉及。
  result.relations.{*}.[N].actions.[N].action_display_name
    string    **参数解释**：
    关联行为名称。
    **取值范围**：
    不涉及。
  result.relations.{*}.[N].actions.[N].relate_object_list.[N].object_type
    string    **参数解释**：
    实体的种类。
    **取值范围**：
    不涉及。
  result.relations.{*}.[N].actions.[N].relate_object_list.[N].categories.[N]
    array<string>    **参数解释**：
    类型列表。
    **取值范围**：
    不涉及。
  result.relations.{*}.[N].relate_type
    string    **参数解释**：
    动作行为。
    **取值范围**：
    - ONE_TO_ONE 一对一
    - ONE_TO_MANY 一对多
    - MANY_TO_ONE 多对一
    - MANY_TO_MANY 多对多
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "result": {
    "relations": {
      "{*}": [
        {
          "actions": [
            {
              "action": "string",
              "action_display_name": "string",
              "relate_object_list": [
                {
                  "categories": [
                    "string"
                  ],
                  "object_type": "string"
                }
              ]
            }
          ],
          "categories": [
            "string"
          ],
          "description": "string",
          "display_scope": "string",
          "link_field_code": "string",
          "relate_type": "string",
          "relation_name": "string",
          "type": "string"
        }
      ]
    }
  },
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02174103",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
