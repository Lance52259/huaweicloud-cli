# DeleteOpsEvaluator

该接口用于通过指定的评估器ID删除对应的评估工具定义，是从系统资产库中彻底移除单条评测标准的不可逆操作。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/evaluators/{{evaluator_id}}`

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
    存在的评估器ID。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts DeleteOpsEvaluator --cli-profile=profileName --evaluator_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
