# ListOpsEvaluationTaskCustomLabels

该接口用于查询评估任务的所有自定义标签，返回标签ID、类型、创建时间等详细信息，支持分页查询和筛选，适用于标签管理和查询的场景。
适用场景：
- 查看评估任务使用的所有分类标记。
- 分析自定义标签的使用情况和分布特征。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/{{task_id}}/custom-labels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符（ID）。通过此ID可以获取该任务下的详细列表数据。
    **约束限制：**
    字符长度在0到100之间。
    **取值范围：**
    长度为0到100个字符的字符串。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    单次查询返回的最大记录数量。用于控制分页查询时每页显示的数据条数。
    **约束限制：**
    必须为整数，且大小在1到100之间。
    **取值范围：**
    1-100。
    **默认取值：**
    10。
  --offset
    optional    integer    query    **参数解释：**
    分页查询的起始偏移量。用于指定从满足条件的第几条记录开始返回，常与 limit参数配合实现分页功能。
    **约束限制：**
    必须为整数，且大小在0到10,000之间。
    **取值范围：**
    0-10000。
    **默认取值：**
    0。
```

## 请求示例

```bash
hcloud AgentArts ListOpsEvaluationTaskCustomLabels --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    **参数解释：**
    提示信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    固定为 query succeed。
    **默认取值：**
    不涉及。
  code
    integer    **参数解释：**
    业务状态码。
    **约束限制：**
    不涉及。
    **取值范围：**
    固定为 200。
    **默认取值：**
    不涉及。
  data.[N].id
    string    **参数解释：**
    记录唯一标识（MongoDB ObjectId）。
    **约束限制：**
    不涉及。
    **取值范围：**
    24位十六进制字符串。
    **默认取值：**
    不涉及。
  data.[N].task_id
    string    **参数解释：**
    任务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.[N].account_id
    string    **参数解释：**
    租户账号ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.[N].tag_id
    string    **参数解释：**
    标签ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.[N].tag_type
    string    **参数解释：**
    标签类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.[N].create_at
    string    **参数解释：**
    创建时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    ISO 8601 时间格式。
    **默认取值：**
    不涉及。
  data.[N].update_at
    string    **参数解释：**
    更新时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    ISO 8601 时间格式。
    **默认取值：**
    不涉及。
  data.[N].is_delete
    boolean    **参数解释：**
    是否已删除标记。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：已删除
    - false：未删除
    **默认取值：**
    不涉及。
  total
    integer    **参数解释：**
    满足查询条件的记录总数。
    **约束限制：**
    不涉及。
    **取值范围：**
    非负整数。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "data": [
      {
        "created_at": "2026-02-27T03:09:53.799Z",
        "id": "69a10b01c5f357f3aebe434f",
        "tag_id": "a64cd819-6f91-4568-9f2f-57ef9562ab7b",
        "tag_type": "free_text",
        "task_id": "24545415455",
        "updated_at": "2026-02-27T03:09:53.799Z",
        "user_id": ""
      },
      {
        "created_at": "2026-02-27T03:09:53.799Z",
        "id": "69a10b01c5f357f3aebe4350",
        "tag_id": "a64cd819-6f91-4568-9f2f-57ef9562ab7b",
        "tag_type": "free_text",
        "task_id": "24545415455",
        "updated_at": "2026-02-27T03:09:53.799Z",
        "user_id": ""
      },
      {
        "created_at": "2026-02-27T03:09:50.097Z",
        "id": "69a10afbc5f357f3aebe4316",
        "tag_id": "a64cd819-6f91-4568-9f2f-57ef9562ab7b",
        "tag_type": "free_text",
        "task_id": "24545415455",
        "updated_at": "2026-02-27T03:09:50.097Z",
        "user_id": ""
      }
    ],
    "total": 12
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
