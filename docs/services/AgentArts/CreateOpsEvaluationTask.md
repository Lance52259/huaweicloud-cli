# CreateOpsEvaluationTask

该接口用于创建新的评估任务，支持离线和在线评估模式，灵活配置评估参数和数据源，适用于各类模型评估和数据质量验证的场景。
适用场景：
- 启动新的离线评估任务进行模型质量测试。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluation-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --account_id
    optional    string    body    **参数解释：**
    租户账号ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --creator
    optional    string    body    **参数解释：**
    创建人用户名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --dataset_id
    optional    string    body    **参数解释：**
    评测集ID，离线任务使用的数据集唯一标识符，用于指定评估的数据来源。
    通过1.1-创建评测集 - CreateOpsDataset获取。
    **约束限制：**
    字符串类型，最大长度为36。
    **取值范围：**
    字符长度0-36，符合通用唯一识别码(UUID)标准的字符串。
    **默认取值：**
    不涉及。
  --dataset_name
    optional    string    body    **参数解释：**
    评测集名称，离线任务使用的评测集显示名称。
    **约束限制：**
    字符串类型，最小长度为2，最大长度为100。
    **取值范围：**
    字符长度2-100。
    **默认取值：**
    不涉及。
  --dataset_version
    optional    string    body    **参数解释：**
    评测集版本号，离线任务使用的评测集版本标识。
    **约束限制：**
    字符串类型，最大长度为36。
    **取值范围：**
    字符长度0-36，系统内有效的评测集版本标识。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    评估任务的描述信息，详细说明任务的目的、范围和预期结果等背景信息。
    **约束限制：**
    字符串类型，最大长度为400。
    **取值范围：**
    字符长度0-400。
    **默认取值：**
    不涉及。
  --domain_id
    optional    string    body    **参数解释：**
    租户域ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --eval_mode
    optional    string    body    **参数解释：**
    评估模式，指定任务是在线评估还是离线评估，影响任务的执行环境和策略。
    **约束限制：**
    字符串类型，最小长度为1，最大长度为36。
    **取值范围：**
    枚举值：OFFLINE（离线）、ONLINE（在线）。字符最小长度为1，最大长度为36。
    **默认取值：**
    OFFLINE。
  --evaluation_object_config
    optional    object    body    **参数解释：**
    评估对象配置，指定被评估的对象信息（如模型、流等）。
    **约束限制：**
    结构化对象。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --human_read_version
    optional    string    body    **参数解释：**
    评测集版本，离线任务使用的评测集可读版本标识。
    **约束限制：**
    字符串类型，最大长度为36。
    **取值范围：**
    字符长度0-36，如0.0.1格式。
    **默认取值：**
    不涉及。
  --input_source.offline_config.evaluator_config.[N].evaluator_id
    optional    string    body    **参数解释：**
    评估器的唯一标识符。
    **约束限制：**
    1到36字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --input_source.offline_config.evaluator_config.[N].evaluator_name
    optional    string    body    **参数解释：**
    评估器的显示名称。
    **约束限制：**
    1到100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --input_source.offline_config.evaluator_config.[N].evaluator_variable_mapping.{*}.field_name
    optional    string    body    **参数解释：**
    数据源对应的具体字段名。
    **约束限制：**
    1到200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --input_source.offline_config.evaluator_config.[N].evaluator_variable_mapping.{*}.source
    optional    string    body    **参数解释：**
    指定评估器变量的数据来源。
    **约束限制：**
    1到36字符。
    **取值范围：**
    dataset, agent_output。
    **默认取值：**
    不涉及。
  --input_source.offline_config.evaluator_config.[N].evaluator_version
    optional    string    body    **参数解释：**
    评估器的版本号。
    **约束限制：**
    1到36字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --input_source_type
    optional    string    body    **参数解释：**
    评估数据来源，指定评估数据的类型和来源，影响数据的获取方式。
    **约束限制：**
    字符串类型，最大长度为36。
    **取值范围：**
    字符长度1-36，枚举值：DATASET_DYNAMIC、DATASET_STATIC、TRACE_STREAM。
    **默认取值：**
    DATASET_DYNAMIC。
  --name
    optional    string    body    **参数解释：**
    评估任务的名称，用于标识和区分不同的评估任务，方便管理和查找。
    **约束限制：**
    字符串类型，最小长度为4，最大长度为100。
    **取值范围：**
    字符长度4-100。
    **默认取值：**
    不涉及。
  --run_at
    optional    string    body    **参数解释：**
    计划执行时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    ISO 8601 时间格式，长度范围为0~40。
    **默认取值：**
    不涉及。
  --runtime_config.concurrency
    optional    integer    body    **参数解释：**
    任务执行的并发数配置。
    **约束限制：**
    1到100之间的整数。
    **取值范围：**
    1 - 100。
    **默认取值：**
    不涉及。
  --runtime_config.continue_on_exception
    optional    boolean    body    **参数解释：**
    异常处理策略，是否在遇到非致命异常时继续。
    **约束限制：**
    不涉及。
    **取值范围：**
    true, false。
    **默认取值：**
    不涉及。
  --runtime_config.execution_time
    optional    integer    body    **参数解释：**
    任务的预定执行时间（Unix 时间戳）。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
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

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts CreateOpsEvaluationTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateOpsEvaluationTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "account_id": "string",
    "creator": "string",
    "dataset_id": "8f245ce1-aac2-47bf-a6cf-4ea8839fb8c9",
    "dataset_name": "OMGEval评测集",
    "dataset_version": "bd6a8268-c45f-465c-bf10-6ceda5a1d9b6",
    "description": "调用workflow测试14",
    "domain_id": "string",
    "eval_mode": "OFFLINE",
    "evaluation_object_config": {},
    "human_read_version": "0.0.1",
    "input_source": {
      "offline_config": {
        "evaluator_config": [
          {
            "evaluator_id": "builtin0001",
            "evaluator_name": "正确性",
            "evaluator_variable_mapping": {
              "{*}": {
                "field_name": "instruction",
                "source": "dataset"
              }
            },
            "evaluator_version": "1.0.0"
          }
        ]
      }
    },
    "input_source_type": "DATASET_DYNAMIC",
    "name": "hzx-4",
    "run_at": "string",
    "runtime_config": {
      "concurrency": 5,
      "continue_on_exception": true,
      "execution_time": "1768555998000"
    },
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts CreateOpsEvaluationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    创建成功的评估任务ID。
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
{
  "data": {
    "task_id": "1769499746650415700514"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03400001",
  "error_msg": "请求错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
