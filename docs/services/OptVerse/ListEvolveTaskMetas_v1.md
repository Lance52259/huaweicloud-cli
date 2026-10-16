# ListEvolveTaskMetas

批量查询演化项目列表

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/llm4ad/evolve-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm_id
    required    string    query    **参数解释**：
    关联的算法设计项目。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --limit
    optional    integer    query    **参数解释**：
    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。
    **约束限制**：
    不涉及
    **取值范围**：
    [1,1000]
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。
    **约束限制**：
    不涉及
    **取值范围**：
    [0,100000000]
    **默认取值**：
    0
  --sort_dir
    optional    string    query    **参数解释**：
    排序规则，目前默认创建时间降序。
    **约束限制**：
    不涉及
    **取值范围**：
    - DESC：降序
    - ASC：升序
    **默认取值**：
    DESC
  --status_list
    optional    array<string>    query    **参数解释**：
    任务状态列表。
    **约束限制**：
    不涉及
    **取值范围**：
    - DRAFT：草稿
    - PENDING：初始化
    - RUNNING：运行中
    - FINISHED：已完成
    - STOPPED：已停止
    - FAILED：失败
    **默认取值**：
    不涉及
  --task_name
    optional    string    query    **参数解释**：
    任务名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --user_name
    optional    string    query    **参数解释**：
    用户名。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud OptVerse ListEvolveTaskMetas/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse ListEvolveTaskMetas/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm_id": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "status_list": [
      "value1"
    ],
    "task_name": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud OptVerse ListEvolveTaskMetas/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].id
    string    **参数解释**：
    任务标识符。
    **约束限制**：
    不涉及
    **取值范围**：
    长度[1-128]
    **默认取值**：
    不涉及
  tasks.[N].name
    string    **参数解释**：
    优化任务名称。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  tasks.[N].description
    string    优化任务描述
  tasks.[N].user_id
    string    **参数解释**：
    用户标识符。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  tasks.[N].user_name
    string    用户名
  tasks.[N].output_path
    string    **参数解释**：
    优化结果存储路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  tasks.[N].algorithm_id
    string    **参数解释**：
    关联的算法设计项目。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  tasks.[N].algorithm_file
    string    **参数解释**：
    关联的算法文件路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,256]。
    **默认取值**：
    不涉及
  tasks.[N].algorithm_func_name
    string    **参数解释**：
    算法函数名。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,256]。
    **默认取值**：
    不涉及
  tasks.[N].task_progress
    number    **参数解释**：
    算法进度。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,1]。
    **默认取值**：
    不涉及
  tasks.[N].status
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
  tasks.[N].evaluator_file
    string    **参数解释**：
    评估器文件路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,65536]。
    **默认取值**：
    不涉及
  tasks.[N].evaluator_func_name
    string    **参数解释**：
    评估器算法函数名。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,256]。
    **默认取值**：
    不涉及
  tasks.[N].evaluator_baseline
    string    **参数解释**：
    评估基线文件路径。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,65536]。
    **默认取值**：
    不涉及
  tasks.[N].evaluator_baseline_func_name
    string    **参数解释**：
    评估基线算法函数名。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,256]。
    **默认取值**：
    不涉及
  tasks.[N].evaluator_parameter.llm_models.[N]
    array<string>    **参数解释**：
    使用的llm模型列表。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,30]。
    **默认取值**：
    不涉及
  tasks.[N].evaluator_parameter.evaluator_max_workers
    integer    **参数解释**：
    最大评估数量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,32]。
    **默认取值**：
    不涉及
  tasks.[N].evaluator_parameter.search_max_workers
    integer    **参数解释**：
    最大生成数量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,32]。
    **默认取值**：
    不涉及
  tasks.[N].evaluator_parameter.search_iterations
    integer    **参数解释**：
    最大演化轮次。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,100]。
    **默认取值**：
    不涉及
  tasks.[N].evaluator_parameter.smaller_better
    boolean    **参数解释**：
    评估器返回值是越大越好还是越小越好。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围true，false。
    **默认取值**：
    true
  tasks.[N].evaluator_parameter.search_population_size
    integer    **参数解释**：
    种群数量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,32]。
    **默认取值**：
    不涉及
  tasks.[N].cluster_id
    string    **参数解释**：
    关联CCE集群ID。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,128]。
    **默认取值**：
    不涉及
  tasks.[N].meta_create_at
    integer    **参数解释**：
    演化任务创建时间,单位毫秒。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  tasks.[N].meta_start_at
    integer    **参数解释**：
    演化任务启动时间,单位毫秒。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  tasks.[N].meta_finish_at
    integer    **参数解释**：
    演化任务完成时间,单位毫秒。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  tasks.[N].visibility
    string    **参数解释**：
    项目可见性。
    **约束限制**：
    不涉及
    **取值范围**：
    * 公共: PUBLIC
    * 私有: PRIVATE
    **默认取值**：
    不涉及
  total_records
    integer    查询列表总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "description": 11003325,
      "id": 12314124141515,
      "name": "test"
    }
  ],
  "total_records": 10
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
