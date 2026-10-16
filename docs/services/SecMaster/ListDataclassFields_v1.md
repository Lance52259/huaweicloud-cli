# ListDataclassFields

查询字段列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses/{{dataclass_id}}/fields`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dataclass_id
    required    string    path    **参数解释：**
    数据类id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --field_category
    optional    string    query    字段分类
  --is_built_in
    optional    boolean    query    是否内置
  --limit
    optional    integer    query    **参数解释：**
    数据量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --mapping
    optional    boolean    query    是否展示在分类映射外的其他地方
  --name
    optional    string    query    名称查询
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud SecMaster ListDataclassFields/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListDataclassFields/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "dataclass_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "field_category": "value",
    "is_built_in": true,
    "limit": 1,
    "mapping": true,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud SecMaster ListDataclassFields/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  field_details.[N].id
    string    字段Id
  field_details.[N].cloud_pack_version
    string    订阅包版本
  field_details.[N].business_id
    string    关联业务id
  field_details.[N].business_type
    string    关联业务
  field_details.[N].dataclass_name
    string    数据类名称
  field_details.[N].business_code
    string    字段业务编码
  field_details.[N].field_key
    string    字段key
  field_details.[N].name
    string    字段名称
  field_details.[N].description
    string    字段描述
  field_details.[N].default_value
    string    默认值
  field_details.[N].display_type
    string    显示类型
  field_details.[N].field_type
    string    **参数解释：**
    字段类型
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    - String: 字符串
      Object: 对象
      Timestamp: 时间
      Integer: 整型
      List<String>: 字符串数组
      Numeric: 数字
      Boolean: 布尔值
      List<Object>: 对象数组
      Long: 长整型
      Enum: 枚举
      Double: 双精度浮点数
      Float: 浮点数
      Password: 密码
    
    **默认取值：**
    不涉及
  field_details.[N].extra_json
    string    附加json
  field_details.[N].field_tooltip
    string    工具提示
  field_details.[N].iu_type
    string    输入输出类型
  field_details.[N].used_by
    string    使用业务
  field_details.[N].json_schema
    string    json模式
  field_details.[N].is_built_in
    boolean    是否内置，true内置，false非内置
  field_details.[N].case_sensitive
    boolean    大小写敏感，true敏感，false不敏感
  field_details.[N].read_only
    boolean    只读模式，true只读，false非只读
  field_details.[N].required
    boolean    是否必填，true必填，false非必填
  field_details.[N].searchable
    boolean    可搜索，true可搜索，false非可搜索
  field_details.[N].visible
    boolean    可见，true可见，false非可见
  field_details.[N].maintainable
    boolean    可维护，true可维护，false非可维护
  field_details.[N].editable
    boolean    可编辑，true可编辑，false非可编辑
  field_details.[N].creatable
    boolean    可创建，true可创建，false非可创建
  field_details.[N].mapping
    boolean    是否展示在分类映射外的其他地方
  field_details.[N].target_api
    string    目标api
  field_details.[N].creator_id
    string    创建人id
  field_details.[N].creator_name
    string    创建人名称
  field_details.[N].modifier_id
    string    修改人id
  field_details.[N].modifier_name
    string    修改人名称
  field_details.[N].create_time
    string    创建时间
  field_details.[N].update_time
    string    修改时间
  total
    number    数据总量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "field_details": [
    {
      "business_code": "Whitelist",
      "cloud_pack_version": "v1",
      "create_time": "2025-04-09T14:39:19Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "default_value": "value",
      "description": "白名单应用的数据类ID",
      "display_type": "text",
      "field_key": "dataclass_id",
      "field_type": "String",
      "id": "3e94505d-478f-4619-bef9-2c60a9fe3401",
      "is_built_in": true,
      "mapping": true,
      "name": "数据类型ID",
      "required": true,
      "update_time": "2025-04-09T14:39:19Z+0800",
      "visible": true
    }
  ],
  "total": 41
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
