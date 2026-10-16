# CheckOpsEvaluationTaskName

该接口用于检查指定的评估任务名称是否已存在，返回名称唯一性验证结果，适用于创建新任务前验证任务名称可用性的场景。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/name/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_name
    required    string    query    **参数解释：**
    指定评估任务名称，需保证唯一性。
    **约束限制：**
    字符串类型，最大长度100字符。
    **取值范围：**
    字符串长度不超过100。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts CheckOpsEvaluationTaskName --cli-profile=profileName --task_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    boolean    **参数解释：**
    任务名称是否已存在。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：任务名称已存在
    - false：任务名称可用
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
