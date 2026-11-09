# UpdateLayoutField

更新布局字段

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/fields/{{field_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --field_id
    required    string    path    字段ID
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --aopworkflow_id
    optional    string    body    字段绑定的流程id
  --aopworkflow_version_id
    optional    string    body    字段绑定的流程版本id
  --boa_version
    optional    string    body    BOA底座版本
  --creatable
    optional    boolean    body    可创建，true可创建，false非可创建
  --default_value
    optional    string    body    默认值
  --description
    optional    string    body    字段描述
  --display_type
    optional    string    body    显示类型
  --editable
    optional    boolean    body    可编辑，true可编辑，false非可编辑
  --extra_json
    optional    string    body    附加json
  --field_tooltip
    optional    string    body    工具提示
  --field_type
    optional    string    body    字段类型，如shorttext,radio,grid等
  --json_schema
    optional    string    body    json模式
  --layout_id
    optional    string    body    布局ID
  --maintainable
    optional    boolean    body    可维护，true可维护，false非可维护
  --name
    optional    string    body    字段名称
  --playbook_id
    optional    string    body    字段绑定的剧本id
  --playbook_version_id
    optional    string    body    字段绑定的剧本版本id
  --readonly
    optional    boolean    body    只读模式，true只读，false非只读
  --required
    optional    boolean    body    是否必填，true必填，false非必填
  --searchable
    optional    boolean    body    可搜索，true可搜索，false非可搜索
  --visible
    optional    boolean    body    可见，true可见，false非可见
  --wizard_id
    optional    string    body    字段绑定的页面id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateLayoutField/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateLayoutField/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "aopworkflow_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "aopworkflow_version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "boa_version": "V3",
    "creatable": false,
    "default_value": "test",
    "description": "description",
    "display_type": "type",
    "editable": false,
    "extra_json": "extra_json",
    "field_tooltip": "tips",
    "field_type": "shorttext",
    "json_schema": "json_schema",
    "layout_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "maintainable": false,
    "name": "name",
    "playbook_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "playbook_version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "readonly": false,
    "required": false,
    "searchable": false,
    "visible": false,
    "wizard_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
  },
  "path": {
    "field_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateLayoutField/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    字段ID
  cloud_pack_id
    string    订阅包id
  cloud_pack_name
    string    订阅包名称
  dataclass_id
    string    数据类ID
  cloud_pack_version
    string    订阅包版本
  field_key
    string    字段key
  name
    string    字段名称
  description
    string    字段描述
  en_description
    string    字段英文描述
  default_value
    string    默认值
  en_default_value
    string    字段英文默认值
  field_type
    string    字段类型，如shorttext,radio,grid等
  extra_json
    string    附加json
  field_tooltip
    string    工具提示
  en_field_tooltip
    string    英文工具提示
  json_schema
    string    json模式
  is_built_in
    boolean    是否内置，true内置，false非内置
  read_only
    boolean    只读模式，true只读，false非只读
  required
    boolean    是否必填，true必填，false非必填
  searchable
    boolean    可搜索，true可搜索，false非可搜索
  visible
    boolean    可见，true可见，false非可见
  maintainable
    boolean    可维护，true可维护，false非可维护
  editable
    boolean    可编辑，true可编辑，false非可编辑
  creatable
    boolean    可创建，true可创建，false非可创建
  creator_id
    string    创建者ID
  creator_name
    string    创建者名称
  modifier_id
    string    修改者ID
  modifier_name
    string    修改者名称
  create_time
    string    创建时间
  update_time
    string    更新时间
  wizard_id
    string    字段绑定的页面id
  aopworkflow_id
    string    字段绑定的流程id
  aopworkflow_version_id
    string    字段绑定的流程版本id
  playbook_id
    string    字段绑定的剧本id
  playbook_version_id
    string    字段绑定的剧本版本id
  boa_version
    string    BOA底座版本
  version
    string    安全云脑版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "boa_version": "v3",
  "creatable": false,
  "create_time": "2025-12-20T11:12:30Z+0800",
  "creator_id": "7cdfd39950744fc1aff40555a94310f4",
  "creator_name": "SCC_InfrastructureSecurityService",
  "default_value": "test",
  "editable": false,
  "extra_json": "eyJuYW1lIjoi5qCRIiwiZmllbGRfa2V5IjoidHJlZSIsImVkaXRhYmxlSW5DdXJTcGFjZSI6ZmFsc2V9",
  "field_key": "tree",
  "id": "91c6674c-3e6e-422d-841e-036a0890801e",
  "is_built_in": false,
  "maintainable": false,
  "name": "test_yRn2n",
  "required": false,
  "searchable": false,
  "visible": false
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
