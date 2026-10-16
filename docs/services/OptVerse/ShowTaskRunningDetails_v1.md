# ShowTaskRunningDetails

获取某一演化任务运行详情

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/llm4ad/evolve-tasks/{{evolve_task_id}}/stats`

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
  --type
    required    string    query    **参数解释**：
    统计信息类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * PROGRESS： 进度信息。
    * SUMMARY:   结果统计值。
    * BEST_RESULT:  最优结果的commitId。
    * GENERATION_STATS: 各迭代的统计值。
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud OptVerse ShowTaskRunningDetails/v1 --cli-profile=profileName --project_id=value --evolve_task_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_finish_at": 0,
  "meta_start_at": 0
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
