# ListScrumJobCache

查询缓存。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v3/job-cache/list-cache`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --projectUUId
    optional    string    body    **参数解释**：
    项目的32位uuid，项目唯一标识，通过[查询项目列表](ListProjectsV4.xml)接口获取，响应消息体中的**project_id**字段的值就是项目ID。
    **约束限制**：
    32位的数字和字母组成的字符串。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --type
    optional    string    body    **参数解释：**
    字段类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    backlog。
```

## 请求示例

```bash
hcloud ProjectMan ListScrumJobCache --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.fields.[N].id
    string    字段唯一标识。
  result.fields.[N].code
    string    字段编码。在项目中使用时一般使用code作为字段标识而不是字段ID。
  result.fields.[N].display_name
    string    字段显示名称。
  result.fields.[N].created_by
    string    字段创建人ID。
  result.fields.[N].created_date
    string    字段创建时间。时间戳格式，单位毫秒。
  result.fields.[N].modified_by
    string    字段最后修改人ID。
  result.fields.[N].modified_date
    string    字段最后修改时间。时间戳格式，单位毫秒。
  result.fields.[N].field_type
    string    字段类型标识。
  result.fields.[N].field_type_id
    string    字段类型ID。用于区分不同的字段类型。
  result.fields.[N].field_type_name
    string    字段类型名称。如单选列表、多选列表、多行文本等。
  result.fields.[N].definition_type
    string    字段定义类型。用于区分系统字段和自定义字段。
  result.fields.[N].show_on_card
    boolean    是否显示在云服务类型的迭代看板卡片模式中。
  result.fields.[N].optional
    boolean    字段是否为必填项。
  result.fields.[N].controlled
    boolean    字段是否受控。如果工作项已经基线，修改受控字段值时会触发变更评审。
  result.fields.[N].immutable
    boolean    字段是否不可变。更新接口无法更新不可变字段。
  result.fields.[N].no
    integer    字段排序序号。数值越小越靠前显示。
  result.fields.[N].default_value
    string    字段默认值。创建工作项时自动填充。
  result.fields.[N].option.[N].id
    string    选项id
  result.fields.[N].option.[N].code
    string    选项code值
  result.fields.[N].option.[N].display_value
    string    选项显示名称
  result.fields.[N].option.[N].value
    string    选项唯一标识
  result.fields.[N].option.[N].level
    integer    选项层级。用于区分层级字段的层级
  result.fields.[N].option.[N].sequence
    integer    选项顺序
  result.fields.[N].option.[N].parent_id
    string    父选项id
  result.fields.[N].all_options.[N].id
    string    选项id
  result.fields.[N].all_options.[N].code
    string    选项code值
  result.fields.[N].all_options.[N].display_value
    string    选项显示名称
  result.fields.[N].all_options.[N].value
    string    选项唯一标识
  result.fields.[N].all_options.[N].level
    integer    选项层级。用于区分层级字段的层级
  result.fields.[N].all_options.[N].sequence
    integer    选项顺序
  result.fields.[N].all_options.[N].parent_id
    string    父选项id
  result.fields.[N].has_same_display_name
    boolean    是否存在同名字段。用于检测字段名称冲突。
  result.visibleFields.[N].id
    string    字段唯一标识。
  result.visibleFields.[N].code
    string    字段编码。在项目中使用时一般使用code作为字段标识而不是字段ID。
  result.visibleFields.[N].display_name
    string    字段显示名称。
  result.visibleFields.[N].created_by
    string    字段创建人ID。
  result.visibleFields.[N].created_date
    string    字段创建时间。时间戳格式，单位毫秒。
  result.visibleFields.[N].modified_by
    string    字段最后修改人ID。
  result.visibleFields.[N].modified_date
    string    字段最后修改时间。时间戳格式，单位毫秒。
  result.visibleFields.[N].field_type
    string    字段类型标识。
  result.visibleFields.[N].field_type_id
    string    字段类型ID。用于区分不同的字段类型。
  result.visibleFields.[N].field_type_name
    string    字段类型名称。如单选列表、多选列表、多行文本等。
  result.visibleFields.[N].definition_type
    string    字段定义类型。用于区分系统字段和自定义字段。
  result.visibleFields.[N].show_on_card
    boolean    是否显示在云服务类型的迭代看板卡片模式中。
  result.visibleFields.[N].optional
    boolean    字段是否为必填项。
  result.visibleFields.[N].controlled
    boolean    字段是否受控。如果工作项已经基线，修改受控字段值时会触发变更评审。
  result.visibleFields.[N].immutable
    boolean    字段是否不可变。更新接口无法更新不可变字段。
  result.visibleFields.[N].no
    integer    字段排序序号。数值越小越靠前显示。
  result.visibleFields.[N].default_value
    string    字段默认值。创建工作项时自动填充。
  result.visibleFields.[N].option.[N].id
    string    选项id
  result.visibleFields.[N].option.[N].code
    string    选项code值
  result.visibleFields.[N].option.[N].display_value
    string    选项显示名称
  result.visibleFields.[N].option.[N].value
    string    选项唯一标识
  result.visibleFields.[N].option.[N].level
    integer    选项层级。用于区分层级字段的层级
  result.visibleFields.[N].option.[N].sequence
    integer    选项顺序
  result.visibleFields.[N].option.[N].parent_id
    string    父选项id
  result.visibleFields.[N].all_options.[N].id
    string    选项id
  result.visibleFields.[N].all_options.[N].code
    string    选项code值
  result.visibleFields.[N].all_options.[N].display_value
    string    选项显示名称
  result.visibleFields.[N].all_options.[N].value
    string    选项唯一标识
  result.visibleFields.[N].all_options.[N].level
    integer    选项层级。用于区分层级字段的层级
  result.visibleFields.[N].all_options.[N].sequence
    integer    选项顺序
  result.visibleFields.[N].all_options.[N].parent_id
    string    父选项id
  result.visibleFields.[N].has_same_display_name
    boolean    是否存在同名字段。用于检测字段名称冲突。
  status
    string    **参数解释：**
    查询缓存的返回状态。
    **取值范围：**
    success：返回成功。
    error：返回失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "string",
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
