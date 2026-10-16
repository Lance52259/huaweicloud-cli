# ListLayoutFieldAll

查询布局字段列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/fields`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --business_code
    optional    string    query    数据类业务编码
  --is_built_in
    optional    boolean    query    是否内置
  --layout_id
    optional    string    query    布局id
  --name
    optional    string    query    名称查询
```

## 请求示例

1. 执行 `hcloud SecMaster ListLayoutFieldAll/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListLayoutFieldAll/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "business_code": "value",
    "is_built_in": true,
    "layout_id": "value",
    "name": "value"
  }
}
```

```bash
hcloud SecMaster ListLayoutFieldAll/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    字段ID
  [N].cloud_pack_id
    string    订阅包id
  [N].cloud_pack_name
    string    订阅包名称
  [N].dataclass_id
    string    数据类ID
  [N].cloud_pack_version
    string    订阅包版本
  [N].field_key
    string    字段key
  [N].name
    string    字段名称
  [N].description
    string    字段描述
  [N].en_description
    string    字段英文描述
  [N].default_value
    string    默认值
  [N].en_default_value
    string    字段英文默认值
  [N].field_type
    string    字段类型，如shorttext,radio,grid等
  [N].extra_json
    string    附加json
  [N].field_tooltip
    string    工具提示
  [N].en_field_tooltip
    string    英文工具提示
  [N].json_schema
    string    json模式
  [N].is_built_in
    boolean    是否内置，true内置，false非内置
  [N].read_only
    boolean    只读模式，true只读，false非只读
  [N].required
    boolean    是否必填，true必填，false非必填
  [N].searchable
    boolean    可搜索，true可搜索，false非可搜索
  [N].visible
    boolean    可见，true可见，false非可见
  [N].maintainable
    boolean    可维护，true可维护，false非可维护
  [N].editable
    boolean    可编辑，true可编辑，false非可编辑
  [N].creatable
    boolean    可创建，true可创建，false非可创建
  [N].creator_id
    string    创建者ID
  [N].creator_name
    string    创建者名称
  [N].modifier_id
    string    修改者ID
  [N].modifier_name
    string    修改者名称
  [N].create_time
    string    创建时间
  [N].update_time
    string    更新时间
  [N].wizard_id
    string    字段绑定的页面id
  [N].aopworkflow_id
    string    字段绑定的流程id
  [N].aopworkflow_version_id
    string    字段绑定的流程版本id
  [N].playbook_id
    string    字段绑定的剧本id
  [N].playbook_version_id
    string    字段绑定的剧本版本id
  [N].boa_version
    string    BOA底座版本
  [N].version
    string    安全云脑版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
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
]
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
