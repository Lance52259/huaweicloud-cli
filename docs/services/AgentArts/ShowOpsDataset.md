# ShowOpsDataset

该接口用于根据评测集ID获取其完整的元数据配置，包括字段结构定义、基本属性及关联的历史发布版本列表。
适用场景：
- 评测配置校验：在启动评估任务前，开发者通过此接口确认评测集的字段是否符合评估任务输入要求。
- 版本回溯与管理：获取评测集下属的所有版本信息，以便进行版本对比或指定特定版本进行操作。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/datasets/{{dataset_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataset_id
    required    string    path    **参数解释：**
    评测集的唯一标识符（ID）
    **约束限制：**
    由英文、数字、“-”、“_”组成，长度为1到64个字符。
    **取值范围：**
    由英文、数字、连字符(-)、下划线(_)组成的1-64位字符串。
    **默认取值：**
    无。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsDataset --cli-profile=profileName --dataset_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    **参数解释：**
    标签键名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  tags.[N].value
    string    **参数解释：**
    标签值，存储该标签键对应的具体内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度0-256个字符。
    **默认取值：**
    不涉及。
  id
    string    **参数解释：**
    评测集的全局唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  name
    string    **参数解释：**
    评测集的显示名称。
    **取值范围：**
    中英文、数字及常见特殊字符。
  can_delete
    boolean    **参数解释：**
    该评测集是否能删除。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：可删除
    - false：不可删除
  description
    string    **参数解释：**
    对该评测集用途或内容的详细文字说明。
    **取值范围：**
    任意字符串。
  is_preset
    boolean    **参数解释：**
    该评测集是否预置。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：已预置
    - false：非预置
  latest_version
    string    **参数解释：**
    该评测集当前已发布的最新版本号。
    **取值范围：**
    自定义的版本名称字符串。
  turn_type
    string    **参数解释：**
    该评测集对话轮次（turn）的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  latest_version_id
    string    **参数解释：**
    最新发布版本对应的唯一标识符ID。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  reference_count
    integer    **参数解释：**
    评测集被引用次数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0到2147483647。
  item_count
    integer    **参数解释：**
    评测集中包含的总记录条数（含未提交的草稿数据）。
    **取值范围：**
    0到2147483647。
  change_uncommitted
    boolean    **参数解释：**
    标识当前草稿态相对于最新发布版本是否有尚未提交的变更。
    **取值范围：**
    - true：有未提交变更
    - false：无变更
  schemas.[N].id
    string    **参数解释：**
    字段的唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  schemas.[N].name
    string    **参数解释：**
    字段的键名（Key），用于在数据条目中作为属性名。
    **取值范围：**
    建议符合变量命名规范的字符串。
  schemas.[N].type
    string    **参数解释：**
    字段的数据类型，定义数据的存储和解析方式。
    **取值范围：**
    支持String, Integer, Float, Boolean, Object, Array<String>,Array<Integer>,Array<Float>,Array<Boolean>,Array<Object> 以及Trajectory。
  schemas.[N].description
    string    **参数解释：**
    对该字段业务含义或用途的详细文字说明。
    **取值范围：**
    描述字段的业务含义或用途的文本，最大长度10000字符。
  schemas.[N].is_required
    boolean    **参数解释：**
    标识该字段在数据条目中是否为必须存在的必填项。
    **取值范围：**
    - true：必填
    - false：选填
  versions.[N].id
    string    **参数解释：**
    版本的唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  versions.[N].version
    string    **参数解释：**
    用户定义的版本号或标签名。
    **取值范围：**
    自定义字符串，如v1.0.0等。
  versions.[N].description
    string    **参数解释：**
    对该版本变更内容或用途的简要描述。
    **取值范围：**
    任意字符串。
  versions.[N].item_count
    integer    **参数解释：**
    该版本快照中包含的数据条目总数。
    **取值范围：**
    0到2147483647。
  versions.[N].created_at
    string    **参数解释：**
    版本的发布创建时间。
    **取值范围：**
    UTC时间格式字符串。
  base_info.created_time
    string    **参数解释：**
    资源的创建时间戳。
    **取值范围：**
    符合标准时间格式的字符串。
  base_info.updated_time
    string    **参数解释：**
    资源的最后更新时间戳。
    **取值范围：**
    符合标准时间格式的字符串。
  base_info.created_by.name
    string    **参数解释：**
    用户在系统中的显示名称。
    **取值范围：**
    中英文、数字。
  base_info.created_by.user_id
    string    **参数解释：**
    用户的系统内唯一标识符（ID）。
    **取值范围：**
    符合系统用户规则的字符串。
  base_info.updated_by.name
    string    **参数解释：**
    用户在系统中的显示名称。
    **取值范围：**
    中英文、数字。
  base_info.updated_by.user_id
    string    **参数解释：**
    用户的系统内唯一标识符（ID）。
    **取值范围：**
    符合系统用户规则的字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "base_info": {
    "created_by": {
      "name": "admin"
    },
    "created_time": "2024-01-10T12:00:00Z",
    "updated_by": {
      "name": "admin"
    },
    "updated_time": "2024-03-20T10:00:00Z"
  },
  "change_uncommitted": true,
  "description": "用于评测问答系统的基准评测的评测集",
  "id": "ds_7590068991923321856",
  "item_count": 150,
  "latest_version": "v1.1.0",
  "latest_version_id": "550e8400-e29b-41d4-a716-446655440001",
  "name": "用户问答评测集",
  "schemas": [
    {
      "description": "用户原始输入",
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "is_required": true,
      "name": "user_input",
      "type": "String"
    },
    {
      "description": "标准参考答案",
      "id": "550e8400-e29b-41d4-a716-446655440005",
      "is_required": false,
      "name": "reference_output",
      "type": "String"
    }
  ],
  "versions": [
    {
      "created_at": "2024-01-10T12:00:00Z",
      "description": "初始基准版",
      "id": "550e8400-e29b-41d4-a716-446655440001",
      "item_count": 100,
      "version": "v1.0.0"
    },
    {
      "created_at": "2024-03-15T09:30:00Z",
      "description": "2024春季增补版",
      "id": "550e8400-e29b-41d4-a716-446655440002",
      "item_count": 150,
      "version": "v1.1.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
