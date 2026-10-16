# ShowTaskResultCommit

获取某一演化任务某次结果的commit文件

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/llm4ad/evolve-tasks/{{evolve_task_id}}/result/{{commit_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --commit_id
    required    string    path    **参数解释**：
    演化任务结果的commit_id。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-256]个字符。
    **默认取值**：
    不涉及
  --evolve_task_id
    required    string    path    **参数解释**：
    演化任务标识符。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --iteration
    required    integer    query    **参数解释**：
    从哪个轮次开始查询。
    **约束限制**：
    不涉及
    **取值范围**：
    [-1-10000]。
    **默认取值**：
    不涉及
  --file_path
    optional    string    query    **参数解释**：
    文件路径，默认值为算法文件，算法文件为空时，会自动去INSIGHT返回。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-896]个字符。
    **默认取值**：
    不涉及
  --type
    optional    string    query    **参数解释**：
    信息类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * CODE: 代码文件
    * INSIGHT: LLM的见解
    * SUMMARY: 结果的汇总指标
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud OptVerse ShowTaskResultCommit/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse ShowTaskResultCommit/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "commit_id": "value",
    "evolve_task_id": "value",
    "project_id": "value"
  },
  "query": {
    "file_path": "value",
    "iteration": 1,
    "type": "value"
  }
}
```

```bash
hcloud OptVerse ShowTaskResultCommit/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  },
  "payload": {
    "item": {
      "data": "base64-encode-string"
    }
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
