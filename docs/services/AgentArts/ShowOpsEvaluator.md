# ShowOpsEvaluator

该接口用于通过指定的评估器ID检索其完整定义信息，包括判分逻辑、参数配置、关联模型及元数据详情，是核对特定评测标准执行细节的核心入口。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluators/{{evaluator_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --evaluator_id
    required    string    path    **参数解释：**
    评估器的唯一标识符（ID）。该参数在路径中指定，用于精确定位需要操作或查询的特定评估器资源。
    **约束限制：**
    长度为 1到100个字符。
    **取值范围：**
    符合评估器ID命名规范的字符串。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluator --cli-profile=profileName --evaluator_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  evaluator.base_info.created_at
    string    **参数解释：**
    评估器的创建时间。
  evaluator.base_info.created_by.user_id
    string    **参数解释：**
    资源创建者的唯一标识符。
  evaluator.base_info.created_by.name
    string    **参数解释：**
    资源创建者的显示名称。
  evaluator.base_info.created_by.avatar_url
    string    **参数解释：**
    创建者的头像链接。
  evaluator.base_info.updated_at
    string    **参数解释：**
    评估器的最近一次更新时间。
  evaluator.base_info.updated_by.user_id
    string    **参数解释：**
    最后一次更新资源的用户的ID。
  evaluator.base_info.updated_by.name
    string    **参数解释：**
    更新者的显示名称。
  evaluator.base_info.updated_by.avatar_url
    string    **参数解释：**
    更新者的头像链接。
  evaluator.evaluator_id
    string    **参数解释：**
    评估器的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.account_id
    string    **参数解释：**
    评估器所属的租户账号ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.name
    string    **参数解释：**
    评估器的名称，用于界面展示和检索。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.description
    string    **参数解释：**
    评估器的功能描述或业务用途说明。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.evaluator_type
    integer    **参数解释：**
    评估器的类型编码，用于区分不同的逻辑实现（如自定义评估器或系统评估器）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 1：模型评估器
    - 2：代码评估器
    - 3：自适应评估器（自适应评估模式，可根据上下文与历史结果动态调整评判规则）
  evaluator.turn_type
    string    **参数解释：**
    评估器的对话轮次类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - single：单轮
    - multi：多轮
  evaluator.latest_version
    string    **参数解释：**
    评估器的最新发布的版本号。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.current_version.description
    string    **参数解释：**
    当前版本的详细描述信息。
    **约束限制：**
    长度为0到10000个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  evaluator.current_version.evaluator_content
    object    **参数解释：**
    评估器的核心配置JSON内容，包含评估逻辑、评分规则等配置项。
    **约束限制：**
    符合评估器配置JSON结构定义。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  evaluator.current_version.version
    string    **参数解释：**
    评估器的版本标识符。
    **约束限制：**
    0到10000字符。
    **取值范围：**
    符合语义化版本格式的字符串，如"v1.0.0"。
    **默认取值：**
    不涉及。
  evaluator.current_version_id
    string    **参数解释：**
    评估器当前生效版本的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.reference_count
    integer    **参数解释：**
    该评估器被评估任务引用的次数。
    **约束限制：**
    不涉及。
    **取值范围：**
    非负整数。
  evaluator.tags.[N].key
    string    **参数解释：**
    标签键名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.tags.[N].value
    string    **参数解释：**
    标签值，存储该标签键对应的具体内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度0-256个字符。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "base_info": {
    "created_at": "2026-04-10T16:58:00Z",
    "created_by": {
      "avatar_url": "avatar_url",
      "name": "name",
      "user_id": "user_id"
    },
    "updated_at": "2026-04-10T17:30:00Z",
    "updated_by": {
      "avatar_url": "https://example.com/avatar.png",
      "name": "name",
      "user_id": "user_id"
    }
  },
  "box_type": "White",
  "builtin": false,
  "current_version": {
    "description": "description",
    "evaluator_content": {},
    "version": "v1.0.0"
  },
  "description": "评估提交的内容是否正确、准确、真实，并完整覆盖核心要点。",
  "evaluator_id": "7590068372975734018",
  "evaluator_type": 1,
  "latest_version": "0.0.2",
  "name": "正确性评估"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
