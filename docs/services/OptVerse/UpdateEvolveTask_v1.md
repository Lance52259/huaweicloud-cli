# UpdateEvolveTask

更新算法演化任务信息

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/llm4ad/evolve-tasks/{{evolve_task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --evolve_task_id
    required    string    path    **参数解释**：
    演化任务标识符。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --algorithm_id
    required    string    body    **参数解释**：
    关联的算法设计项目。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  --description
    required    string    body    **参数解释**：
    优化任务描述。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,65536]。
    **默认取值**：
    不涉及
  --evaluator_baseline
    required    string    body    **参数解释**：
    评估基线文件路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,65536]。
    **默认取值**：
    不涉及
  --evaluator_baseline_func_name
    required    string    body    **参数解释**：
    评估基线算法函数名。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,256]。
    **默认取值**：
    不涉及
  --evaluator_file
    required    string    body    **参数解释**：
    评估器文件路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,65536]。
    **默认取值**：
    不涉及
  --evaluator_func_name
    required    string    body    **参数解释**：
    评估器算法函数名。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,256]。
    **默认取值**：
    不涉及
  --evaluator_parameter.evaluator_max_workers
    required    integer    body    **参数解释**：
    最大评估数量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,32]。
    **默认取值**：
    不涉及
  --evaluator_parameter.llm_models.[N]
    required    array<string>    body    **参数解释**：
    使用的llm模型列表。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,30]。
    **默认取值**：
    不涉及
  --evaluator_parameter.search_iterations
    required    integer    body    **参数解释**：
    最大演化轮次。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,100]。
    **默认取值**：
    不涉及
  --evaluator_parameter.search_max_workers
    required    integer    body    **参数解释**：
    最大生成数量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,32]。
    **默认取值**：
    不涉及
  --evaluator_parameter.search_population_size
    required    integer    body    **参数解释**：
    种群数量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,32]。
    **默认取值**：
    不涉及
  --name
    required    string    body    **参数解释**：
    优化任务名称。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,64]。
    **默认取值**：
    不涉及
  --algorithm_file
    optional    string    body    **参数解释**：
    关联的算法文件路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,256]。
    **默认取值**：
    不涉及
  --algorithm_func_name
    optional    string    body    **参数解释**：
    算法函数名。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,256]。
    **默认取值**：
    不涉及
  --evaluator_parameter.smaller_better
    optional    boolean    body    **参数解释**：
    评估器返回值是越大越好还是越小越好。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围true，false。
    **默认取值**：
    true
  --output_path
    optional    string    body    **参数解释**：
    优化结果存储路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,256]。
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud OptVerse UpdateEvolveTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse UpdateEvolveTask/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "algorithm_file": "value",
    "algorithm_func_name": "value",
    "algorithm_id": "value",
    "description": "value",
    "evaluator_baseline": "value",
    "evaluator_baseline_func_name": "value",
    "evaluator_file": "value",
    "evaluator_func_name": "value",
    "evaluator_parameter": {
      "evaluator_max_workers": 1,
      "llm_models": [
        {}
      ],
      "search_iterations": 1,
      "search_max_workers": 1,
      "search_population_size": 1,
      "smaller_better": true
    },
    "name": "value",
    "output_path": "value"
  },
  "path": {
    "evolve_task_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud OptVerse UpdateEvolveTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_info.cost_time
    integer    **参数解释**：
    请求用时。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  meta_info.current_time
    integer    **参数解释**：
    请求结束时间。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  payload.list.[N]
    array<object>    **参数解释**：
    返回信息列表中单个元素。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及
  payload.page_info.offset
    integer    **参数解释**：
    偏移量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,100000000]。
    **默认取值**：
    不涉及
  payload.page_info.page_size
    integer    **参数解释**：
    每条页数。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,10000]。
    **默认取值**：
    不涉及
  payload.page_info.total
    integer    **参数解释**：
    总条目数。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,100000000]。
    **默认取值**：
    不涉及
  payload.item
    string    **参数解释**：
    返回对象信息。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "cost_time": 0,
    "current_time": 0
  }
}
```
### 错误响应示例（HTTP 400）

```json
{}
```
### 错误响应示例（HTTP 500）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
