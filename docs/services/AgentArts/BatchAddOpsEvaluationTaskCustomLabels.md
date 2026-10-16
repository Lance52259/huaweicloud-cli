# BatchAddOpsEvaluationTaskCustomLabels

该接口用于为评估任务添加自定义标签，支持批量添加多个标签类型，适用于任务分类管理和数据标记的场景。
适用场景：
- 为评估任务添加新的分类标记和特征标签。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluation-tasks/{{task_id}}/custom-labels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符（ID）。该参数在路径中指定，用于确定需要批量关联自定义标签的目标任务。
    **约束限制：**
    字符长度在0到100之间。
    **取值范围：**
    长度为0到100个字符的字符串。
    **默认取值：**
    不涉及。
  --records.[N].tag_id
    optional    string    body    **参数解释：**
    标签的唯一标识符（ID）。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --records.[N].tag_type
    optional    string    body    **参数解释：**
    标签的类型，用于业务逻辑中区分不同属性。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts BatchAddOpsEvaluationTaskCustomLabels --cli-profile=profileName --task_id=value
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
    固定为 record task relation tag succeed。
  code
    integer    **参数解释：**
    业务状态码。
    **约束限制：**
    不涉及。
    **取值范围：**
    固定为 200。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "msg": "record task relation tag succeed"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
