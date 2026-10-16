# ShowTaskDetails

获取某一演化任务详情

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/llm4ad/evolve-tasks/{{evolve_task_id}}`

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
```

## 请求示例

```bash
hcloud OptVerse ShowTaskDetails/v1 --cli-profile=profileName --project_id=value --evolve_task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    任务标识符。
    **约束限制**：
    不涉及
    **取值范围**：
    长度[1-128]
    **默认取值**：
    不涉及
  name
    string    **参数解释**：
    优化任务名称。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  description
    string    优化任务描述
  user_id
    string    **参数解释**：
    用户标识符。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  user_name
    string    用户名
  output_path
    string    **参数解释**：
    优化结果存储路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  algorithm_id
    string    **参数解释**：
    关联的算法设计项目。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  algorithm_file
    string    **参数解释**：
    关联的算法文件路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,256]。
    **默认取值**：
    不涉及
  algorithm_func_name
    string    **参数解释**：
    算法函数名。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,256]。
    **默认取值**：
    不涉及
  task_progress
    number    **参数解释**：
    算法进度。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,1]。
    **默认取值**：
    不涉及
  status
    string    **参数解释**：
    算法状态。
    **约束限制**：
    不涉及
    **取值范围**：
    * DRAFT: 草稿
    * PENDING: 初始化
    * RUNNING: 运行中
    * STOPPED: 已停止
    * FINISHED: 已完成
    * FAILED: 异常失败
    **默认取值**：
    不涉及
  evaluator_file
    string    **参数解释**：
    评估器文件路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,65536]。
    **默认取值**：
    不涉及
  evaluator_func_name
    string    **参数解释**：
    评估器算法函数名。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,256]。
    **默认取值**：
    不涉及
  evaluator_baseline
    string    **参数解释**：
    评估基线文件路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,65536]。
    **默认取值**：
    不涉及
  evaluator_baseline_func_name
    string    **参数解释**：
    评估基线算法函数名。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,256]。
    **默认取值**：
    不涉及
  evaluator_parameter.llm_models.[N]
    array<string>    **参数解释**：
    使用的llm模型列表。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,30]。
    **默认取值**：
    不涉及
  evaluator_parameter.evaluator_max_workers
    integer    **参数解释**：
    最大评估数量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,32]。
    **默认取值**：
    不涉及
  evaluator_parameter.search_max_workers
    integer    **参数解释**：
    最大生成数量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,32]。
    **默认取值**：
    不涉及
  evaluator_parameter.search_iterations
    integer    **参数解释**：
    最大演化轮次。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,100]。
    **默认取值**：
    不涉及
  evaluator_parameter.smaller_better
    boolean    **参数解释**：
    评估器返回值是越大越好还是越小越好。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围true，false。
    **默认取值**：
    true
  evaluator_parameter.search_population_size
    integer    **参数解释**：
    种群数量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,32]。
    **默认取值**：
    不涉及
  cluster_id
    string    **参数解释**：
    关联CCE集群ID。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  meta_create_at
    integer    **参数解释**：
    演化任务创建时间,单位毫秒。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  meta_start_at
    integer    **参数解释**：
    演化任务启动时间,单位毫秒。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  meta_finish_at
    integer    **参数解释**：
    演化任务完成时间,单位毫秒。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  visibility
    string    **参数解释**：
    项目可见性。
    **约束限制**：
    不涉及
    **取值范围**：
    * 公共: PUBLIC
    * 私有: PRIVATE
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "algorithm_file": "关联的算法文件路径",
  "algorithm_func_name": "abc",
  "algorithm_id": "关联的算法id",
  "description": "任务描述",
  "evaluator_baseline": "评估基线",
  "evaluator_baseline_func_name": "functionname",
  "evaluator_file": "评估函数",
  "evaluator_func_name": "cba",
  "evaluator_parameter": {
    "evaluator_max_workers": 2
  },
  "name": "任务名",
  "output_path": "obs://test"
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
