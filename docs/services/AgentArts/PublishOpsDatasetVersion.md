# PublishOpsDatasetVersion

该接口用于将当前处于草稿状态的数据内容固化，生成一个不可变的历史快照版本，并分配唯一版本ID以确保数据在后续调用中的可追溯性。
适用场景：
- 版本固化：在完成评测集条目的增删改等一系列调整后，通过发布版本将当前数据状态锁定。
- 评测任务关联：为模型评测或训练任务提供一个静态的数据输入源，防止因草稿内容变动导致实验结果不可复现。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/datasets/{{dataset_id}}/versions`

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
  --version_name
    required    string    body    **参数解释：**
    用户定义的版本标签或编号。
    **约束限制：**
    建议长度不超过 100 字符。
    **取值范围：**
    字符串，如 "v1.0"、"20240413_test"。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    该版本的变更摘要或备注信息。
    **约束限制：**
    可选参数；长度0到200字符。
    **取值范围：**
    中英文及常见符号。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts PublishOpsDatasetVersion --cli-profile=profileName --dataset_id=value --version_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_by.name
    string    **参数解释：**
    用户名称。
  created_by.user_id
    string    **参数解释：**
    用户ID。
  id
    string    **参数解释：**
    版本的内部唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  reference_count
    integer    **参数解释：**
    该版本被评估任务引用的次数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~2147483647。
  version
    string    **参数解释：**
    发布的版本显示名称。
    **取值范围：**
    自定义字符串。
  can_delete
    boolean    **参数解释：**
    该版本是否允许被删除。存在被评估任务引用的版本不可删除。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：可删除
    - false：不可删除
  version_num
    integer    **参数解释：**
    系统生成的递增版本序号。
    **取值范围：**
    0到2147483647。
  description
    string    **参数解释：**
    该版本的详细备注说明。
    **取值范围：**
    任意字符串。
  item_count
    integer    **参数解释：**
    该版本快照中包含的数据条目总数。
    **取值范围：**
    0到2147483647。
  schema_snapshot.[N].id
    string    **参数解释：**
    字段的唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  schema_snapshot.[N].name
    string    **参数解释：**
    字段的键名（Key），用于在数据条目中作为属性名。
    **取值范围：**
    建议符合变量命名规范的字符串。
  schema_snapshot.[N].type
    string    **参数解释：**
    字段的数据类型，定义数据的存储和解析方式。
    **取值范围：**
    支持String, Integer, Float, Boolean, Object, Array<String>,Array<Integer>,Array<Float>,Array<Boolean>,Array<Object> 以及Trajectory。
  schema_snapshot.[N].description
    string    **参数解释：**
    对该字段业务含义或用途的详细文字说明。
    **取值范围：**
    描述字段的业务含义或用途的文本，最大长度10000字符。
  schema_snapshot.[N].is_required
    boolean    **参数解释：**
    标识该字段在数据条目中是否为必须存在的必填项。
    **取值范围：**
    - true：必填
    - false：选填
  created_at
    string    **参数解释：**
    版本的正式发布时间。
    **取值范围：**
    UTC 时间字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2024-01-15T10:30:00Z",
  "description": "初始版本",
  "id": "550e8400-e29b-41d4-a716-446655440001",
  "item_count": 100,
  "schema_snapshot": [
    {
      "description": "用户输入内容",
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "is_required": true,
      "name": "input",
      "type": "String"
    }
  ],
  "version": "v1",
  "version_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
