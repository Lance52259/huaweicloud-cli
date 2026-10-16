# ListIssueFields

工作项类型中查询字段模板列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/categories/{{category_id}}/field/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category_id
    required    string    path    工作项类型5位id
  --page
    required    integer    query    页码
  --size
    required    integer    query    每页查询数据数量
```

## 请求示例

```bash
hcloud ProjectMan ListIssueFields --cli-profile=profileName --project_id=value --category_id=value --page=1 --size=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page.page
    string    当前页
  page.size
    string    每页条数
  page.count
    string    数据总数
  result.[N].id
    string    字段唯一标识。
  result.[N].code
    string    字段编码。在项目中使用时一般使用code作为字段标识而不是字段ID。
  result.[N].display_name
    string    字段显示名称。
  result.[N].created_by
    string    字段创建人ID。
  result.[N].created_date
    integer    字段创建时间。时间戳格式，单位毫秒。
  result.[N].modified_by
    string    字段最后修改人ID。
  result.[N].modified_date
    integer    字段最后修改时间。时间戳格式，单位毫秒。
  result.[N].field_type
    string    字段类型标识。
  result.[N].field_type_id
    string    字段类型ID。用于区分不同的字段类型。
  result.[N].field_type_name
    string    字段类型名称。如单选列表、多选列表、多行文本等。
  result.[N].definition_type
    string    字段定义类型。用于区分系统字段和自定义字段。
  result.[N].show_on_card
    boolean    是否显示在云服务类型的迭代看板卡片模式中。
  result.[N].optional
    boolean    字段是否为必填项。
  result.[N].controlled
    boolean    字段是否受控。如果工作项已经基线，修改受控字段值时会触发变更评审。
  result.[N].immutable
    boolean    字段是否不可变。更新接口无法更新不可变字段。
  result.[N].no
    integer    字段排序序号。数值越小越靠前显示。
  result.[N].default_value
    string    字段默认值。创建工作项时自动填充。
  result.[N].option.[N].id
    string    选项id
  result.[N].option.[N].code
    string    选项code值
  result.[N].option.[N].display_value
    string    选项显示名称
  result.[N].option.[N].value
    string    选项唯一标识
  result.[N].option.[N].level
    integer    选项层级。用于区分层级字段的层级
  result.[N].option.[N].sequence
    integer    选项顺序
  result.[N].option.[N].parent_id
    string    父选项id
  result.[N].all_options.[N].id
    string    选项id
  result.[N].all_options.[N].code
    string    选项code值
  result.[N].all_options.[N].display_value
    string    选项显示名称
  result.[N].all_options.[N].value
    string    选项唯一标识
  result.[N].all_options.[N].level
    integer    选项层级。用于区分层级字段的层级
  result.[N].all_options.[N].sequence
    integer    选项顺序
  result.[N].all_options.[N].parent_id
    string    父选项id
  result.[N].has_same_display_name
    boolean    是否存在同名字段。用于检测字段名称冲突。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"page\": {\n    \"page\": 1,\n    \"size\": 10,\n    \"count\": 15\n  },\n  \"result\": [\n    {\n      \"display_name\": \"优先级\",\n      \"created_by\": \"系统\",\n      \"field_type\": \"pick\",\n      \"show_on_card\": false,\n      \"optional\": true,\n      \"all_options\": [\n        {\n          \"id\": \"1135144056192544813\",\n          \"code\": \"高\",\n          \"display_value\": \"高\",\n          \"value\": \"高\",\n          \"level\": 1,\n          \"sequence\": 1\n        }\n      ],\n      \"default_value\": \"\"\n    }\n  ]\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
