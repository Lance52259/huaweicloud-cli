# PublishOpsEvaluatorVersion

该接口用于为指定的评估器创建并发布一个全新的快照版本，通过固化当前的判分逻辑与参数配置，实现评测标准的版本化管理与历史可追溯。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluators/{{evaluator_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --evaluator_id
    required    string    path    **参数解释：**
    评估器的唯一标识符（ID）。该参数用于在路径中指定需要发布新版本的特定评估器。
    **约束限制：**
    长度为1到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    required    string    body    **参数解释：**
    评估器的业务名称。
    **约束限制：**
    长度为1到10000个字符。
    **取值范围：**
    中英文、数字、下划线（_）、中划线（-）组成的字符串。
    **默认取值：**
    不涉及。
  --current_version.description
    optional    string    body    **参数解释：**
    当前版本的详细描述信息。
    **约束限制：**
    长度为0到10000个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --current_version.evaluator_content
    optional    object    body    **参数解释：**
    评估器的核心配置JSON内容，包含评估逻辑、评分规则等配置项。
    **约束限制：**
    符合评估器配置JSON结构定义。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --current_version.version
    optional    string    body    **参数解释：**
    评估器的版本标识符。
    **约束限制：**
    0到10000字符。
    **取值范围：**
    符合语义化版本格式的字符串，如"v1.0.0"。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    对该评估器的功能逻辑和判定准则的详细文字补充。
    **约束限制：**
    长度为0到10000个字符。
    **取值范围：**
    任意字符串。
    **默认取值：**
    不涉及。
  --evaluator_type
    optional    integer    body    **参数解释：**
    评估器的核心执行模式。
    **约束限制：**
    整型数值，取值范围为int32。
    **取值范围：**
    - 1: 模型评估器（模型评估器，基于大语言模型进行智能评判）
    - 2: 代码评估器（代码评估器，基于预设脚本逻辑进行规则判定）
    - 3: 自适应评估器
    **默认取值：**
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值，存储该标签键对应的具体内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度0-256个字符。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts PublishOpsEvaluatorVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts PublishOpsEvaluatorVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "current_version": {
      "description": "value",
      "evaluator_content": "value",
      "version": "value"
    },
    "description": "value",
    "evaluator_type": 1,
    "name": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "evaluator_id": "value"
  }
}
```

```bash
hcloud AgentArts PublishOpsEvaluatorVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version
    string    **参数解释：**
    新发布的评估器版本号。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
