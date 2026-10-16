# ListIpdProjectFields

分页查询字段列表，关键字搜索支持标题、字段类型、创建人搜索。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/fields`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keyword
    optional    string    query    **参数解释**：
    关键字搜索，支持标题、字段类型、创建人搜索。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --limit
    optional    integer    query    **参数解释**：
    分页大小。
    **约束限制**：
    不涉及
    **取值范围**：
    ≥ 1
    **默认取值**：
    20
  --offset
    optional    integer    query    **参数解释**：
    分页起始，从0开始，为limit整数倍。
    **约束限制**：
    取值为limit的倍数。
    **取值范围**：
    ≥ 0
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud ProjectMan ListIpdProjectFields --cli-profile=profileName --project_id=value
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
    请求失败信息。
    **取值范围**：
    不涉及
  result.data.[N].display_name
    string    **参数解释**：
    字段名称。
    **取值范围**：
    不涉及
  result.data.[N].code
    string    **参数解释**：
    字段code。
    **取值范围**：
    不涉及
  result.data.[N].id
    string    **参数解释**：
    字段id。
    **取值范围**：
    不涉及
  result.data.[N].description
    string    **参数解释**：
    字段描述。
    **取值范围**：
    不涉及
  result.data.[N].created_by
    string    **参数解释**：
    字段创建人名称。
    **取值范围**：
    不涉及
  result.data.[N].created_date
    integer    **参数解释**：
    字段创建时间，时间戳格式，示例:1715305846000。
    **取值范围**：
    不涉及
  result.data.[N].modified_by
    string    **参数解释**：
    字段最后更新人名称。
    **取值范围**：
    不涉及
  result.data.[N].definition_type
    string    **参数解释**：
    字段级别。
    **取值范围**：
    1/2/3：系统预设字段。
    4：租户自定义字段
    5：项目自定义字段
  result.data.[N].field_type_name
    string    **参数解释**：
    字段类型名称。
    **取值范围**：
    不涉及
  result.data.[N].required
    boolean    **参数解释**：
    字段在工作项中是否必填，和工作流配置不一致时以工作流为准。
    **取值范围**：
    true（必填）
    false（非必填）
  result.data.[N].controlled
    boolean    **参数解释**：
    字段在工作项中是否受控，修改已基线的工作项受控字段需要走变更评审流程，和工作流配置不一致时以工作流为准。
    **取值范围**：
    true（受控）
    false（非受控）
  result.data.[N].immutable
    boolean    **参数解释**：
    字段在工作项中是否可修改，和工作流配置不一致时以工作流为准。
    **取值范围**：
    true（不可修改）
    false（可修改）
  result.data.[N].no
    integer    **参数解释**：
    字段排序的序号。
    **取值范围**：
    不涉及
  result.data.[N].all_options.[N].id
    string    选项id
  result.data.[N].all_options.[N].code
    string    选项code值
  result.data.[N].all_options.[N].display_value
    string    选项显示名称
  result.data.[N].all_options.[N].value
    string    选项唯一标识
  result.data.[N].all_options.[N].level
    integer    选项层级。用于区分层级字段的层级
  result.data.[N].all_options.[N].sequence
    integer    选项顺序
  result.data.[N].all_options.[N].parent_id
    string    父选项id
  result.total
    integer    **参数解释**：
    项目内字段总数。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "error",
  "result": {
    "data": [
      {
        "all_options": {
          "code": "995629787545247744",
          "display_value": "M1-A",
          "id": "995629787545247744",
          "level": 2,
          "sequence": 1,
          "value": "995629787545247744"
        },
        "code": "module",
        "controlled": true,
        "created_by": "系统",
        "created_date": 1715305846000,
        "definition_type": 4,
        "description": "这是一个描述示例",
        "display_name": "aaaa",
        "field_type_name": "单选列表",
        "id": 10021,
        "immutable": true,
        "modified_by": "系统",
        "no": 0,
        "required": true
      }
    ],
    "total": 50
  },
  "status": "success"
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
