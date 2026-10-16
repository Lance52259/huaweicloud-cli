# ListOpsDatasets

该接口用于分页查询当前项目下的评测集列表，支持按名称模糊检索和更新人筛选，帮助用户实现对评测集资产的全局视图管理。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/datasets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    单次查询返回的最大记录数量。用于控制分页查询时每页显示的数据条数。
    **约束限制：**
    必须为整数，且大小在1到100之间。
    **取值范围：**
    1-100。
    **默认取值：**
    10。
  --name
    optional    string    query    **参数解释：**
    评测集名称检索字段。用于根据评测集的显示名称进行过滤。
    **约束限制：**
    支持模糊匹配，字符串长度限制为0到100个字符。
    **取值范围：**
    中英文、数字及特殊字符组成的字符串。
    **默认取值：**
    无，不传则不进行名称筛选。
  --offset
    optional    integer    query    **参数解释：**
    分页查询的起始偏移量。用于指定从满足条件的第几条记录开始返回，常与 limit参数配合实现分页功能。
    **约束限制：**
    必须为整数，且大小在0到10,000之间。
    **取值范围：**
    0-10000。
    **默认取值：**
    0。
  --updated_by
    optional    string    query    **参数解释：**
    最后更新人标识。支持通过执行最后一次修改操作的用户ID或用户名进行筛选，以便追踪特定人员管理的数据资产。
    **约束限制：**
    字符串长度限制为0到1200个字符。
    **取值范围：**
    系统中存在的有效用户ID或用户名。
    **默认取值：**
    无，不传则不进行更新人筛选。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsDatasets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsDatasets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "updated_by": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsDatasets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datasets.[N].id
    string    **参数解释：**
    评测集的全局唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  datasets.[N].name
    string    **参数解释：**
    评测集的显示名称。
    **取值范围：**
    中英文、数字及常见特殊字符。
  datasets.[N].description
    string    **参数解释：**
    对该评测集用途或内容的详细文字说明。
    **取值范围：**
    任意字符串。
  datasets.[N].latest_version
    string    **参数解释：**
    该评测集当前已发布的最新版本号。
    **取值范围：**
    版本号格式字符串（如v1.0.0）。
  datasets.[N].item_count
    integer    **参数解释：**
    评测集中包含的总记录条数。
    **取值范围：**
    0到2147483647。
  datasets.[N].change_uncommitted
    boolean    **参数解释：**
    标识当前草稿态相对于最新发布版本是否有尚未提交的变更。
    **取值范围：**
    - true：有未提交变更
    - false：无变更
  datasets.[N].schemas.[N].id
    string    **参数解释：**
    字段的唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  datasets.[N].schemas.[N].name
    string    **参数解释：**
    字段的键名（Key），用于在数据条目中作为属性名。
    **取值范围：**
    建议符合变量命名规范的字符串。
  datasets.[N].schemas.[N].type
    string    **参数解释：**
    字段的数据类型，定义数据的存储和解析方式。
    **取值范围：**
    支持String, Integer, Float, Boolean, Object, Array<String>,Array<Integer>,Array<Float>,Array<Boolean>,Array<Object> 以及Trajectory。
  datasets.[N].schemas.[N].description
    string    **参数解释：**
    对该字段业务含义或用途的详细文字说明。
    **取值范围：**
    描述字段的业务含义或用途的文本，最大长度10000字符。
  datasets.[N].schemas.[N].is_required
    boolean    **参数解释：**
    标识该字段在数据条目中是否为必须存在的必填项。
    **取值范围：**
    - true：必填
    - false：选填
  datasets.[N].base_info.created_time
    string    **参数解释：**
    资源的创建时间戳。
    **取值范围：**
    符合标准时间格式的字符串。
  datasets.[N].base_info.updated_time
    string    **参数解释：**
    资源的最后更新时间戳。
    **取值范围：**
    符合标准时间格式的字符串。
  datasets.[N].base_info.created_by.name
    string    **参数解释：**
    用户在系统中的显示名称。
    **取值范围：**
    中英文、数字。
  datasets.[N].base_info.created_by.user_id
    string    **参数解释：**
    用户的系统内唯一标识符（ID）。
    **取值范围：**
    符合系统用户规则的字符串。
  datasets.[N].base_info.updated_by.name
    string    **参数解释：**
    用户在系统中的显示名称。
    **取值范围：**
    中英文、数字。
  datasets.[N].base_info.updated_by.user_id
    string    **参数解释：**
    用户的系统内唯一标识符（ID）。
    **取值范围：**
    符合系统用户规则的字符串。
  datasets.[N].latest_version_id
    string    **参数解释：**
    该评测集当前已发布的最新版本号uuid。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  datasets.[N].turn_type
    string    **参数解释：**
    该评测集对话轮次（turn）的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  datasets.[N].is_preset
    boolean    **参数解释：**
    该评测集是否预置。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 评测集为预置
    - false: 评测集为非预置
  datasets.[N].can_delete
    boolean    **参数解释：**
    该评测集是否能删除。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 可以删除
    - false: 不可删除
  datasets.[N].reference_count
    integer    **参数解释：**
    评测集被引用次数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  datasets.[N].tags.[N].key
    string    **参数解释：**
    标签键名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  datasets.[N].tags.[N].value
    string    **参数解释：**
    标签值，存储该标签键对应的具体内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度0-256个字符。
    **默认取值：**
    不涉及。
  total
    integer    **参数解释：**
    满足查询条件的评测集总数量。
    **取值范围：**
    0到1000000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datasets": [
    {
      "base_info": {
        "created_by": {
          "name": "admin"
        },
        "created_time": "2024-03-20T10:00:00Z",
        "updated_by": {
          "name": "admin"
        },
        "updated_time": "2024-03-21T15:30:00Z"
      },
      "change_uncommitted": false,
      "description": "用于评测问答系统的评测集",
      "id": "550e8400-e29b-41d4-a716-446655440002",
      "item_count": 500,
      "latest_version": "v2",
      "name": "用户问答评测集",
      "schemas": []
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
