# GetModelConfig

获取模型树配置信息

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/model-config`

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
hcloud ProjectMan GetModelConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    响应状态。
    **取值范围**：
    不涉及。
  result.categories.[N]
    array<string>    Category基础信息
  result.category_layer_config.[N].category.tenant_id
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category.modified_by
    string    **参数解释**：
    修改人。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category.modified_date
    string    **参数解释**：
    修改时间。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category.created_by
    string    **参数解释**：
    创建人。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category.created_date
    string    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category.code
    string    **参数解释**：
    对象类型编码。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category.prefix
    string    **参数解释**：
    编号前缀。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category.domain_id
    string    **参数解释**：
    租户下项目空间唯一标识ID。
    **取值范围**：
    - -1：自定义工作项类型
    - 0：预设工作项模型
  result.category_layer_config.[N].category.icon
    string    **参数解释**：
    图标。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category.color
    string    **参数解释**：
    颜色。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category.description
    string    **参数解释**：
    描述信息。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category.definition_type
    integer    **参数解释**：
    定义类型。
    **取值范围**：
    - 1~3 系统级别
    - 4 租户级别
  result.category_layer_config.[N].category.type_id
    string    **参数解释**：
    类别ID。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].link_parent_field
    string    **参数解释**：
    父类字段。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].id
    string    **参数解释**：
    工作项层级ID。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].code
    string    **参数解释**：
    层级对象类型编码。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category_code
    string    **参数解释**：
    对象类型编码。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].category_id
    string    **参数解释**：
    对象类型ID。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].layer_type
    string    **参数解释**：
    层级类型。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].parent_id
    string    **参数解释**：
    父ID。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].root_id
    string    **参数解释**：
    根工作项ID。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].position_x
    integer    **参数解释**：
    画布X轴坐标。
    **取值范围**：
    不涉及。
  result.category_layer_config.[N].position_y
    integer    **参数解释**：
    画布Y轴坐标。
    **取值范围**：
    不涉及。
  result.feature_page_link_template
    string    **参数解释**：
    工作项功能页面跳转链接模板。
    **取值范围**：
    不涉及。
  message
    string    **参数解释**：
    响应信息。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "result": {
    "categories": [
      {
        "code": "string",
        "color": "string",
        "created_by": "string",
        "created_date": "string",
        "definition_type": 0,
        "description": "string",
        "domain_id": -1,
        "icon": "string",
        "modified_by": "string",
        "modified_date": "string",
        "prefix": "string",
        "tenant_id": "string",
        "type_id": "string"
      }
    ],
    "category_layer_config": [
      {
        "category": {
          "code": "string",
          "color": "string",
          "created_by": "string",
          "created_date": "string",
          "definition_type": 0,
          "description": "string",
          "domain_id": -1,
          "icon": "string",
          "modified_by": "string",
          "modified_date": "string",
          "prefix": "string",
          "tenant_id": "string",
          "type_id": "string"
        },
        "category_code": "string",
        "category_id": "string",
        "children": [
          null
        ],
        "code": "string",
        "id": "string",
        "layer_type": "string",
        "link_parent_field": "string",
        "parent_id": "string",
        "position_x": 0,
        "position_y": 0,
        "root_id": "string"
      }
    ],
    "feature_page_link_template": "string"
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
