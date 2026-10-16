# ListOpsDatasetItemsImportTasks

该接口用于分页查询指定评测集下所有异步导入任务的执行状态、实时进度及详细统计信息，支持通过任务ID进行精确过滤。
适用场景：
- 进度查看：在提交大规模数据导入请求后，实时跟踪任务的完成百分比与当前处理状态。
- 历史追溯：复盘评测集内容的来源、导入时间及各批次任务的执行结果。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/datasets/{{dataset_id}}/items/import/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataset_id
    required    string    path    **参数解释：**
    评测集的唯一标识符（ID）
    **约束限制：**
    由英文、数字、“-”、“_”组成，长度为1到64个字符。
    **取值范围：**
    由英文、数字、连字符(-)、下划线(_)组成的1-64位字符串。
    **默认取值：**
    无。
  --task_id
    optional    string    query    **参数解释：**
    导入任务的唯一标识符（ID）。通过此参数可以筛选出特定导入任务产生的评测集记录。
    **约束限制：**
    长度为0到100个字符。
    **取值范围：**
    符合UUID标准的字符串。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ListOpsDatasetItemsImportTasks --cli-profile=profileName --dataset_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  import_tasks.[N].task_id
    string    **参数解释：**
    导入任务的唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  import_tasks.[N].status
    string    **参数解释：**
    导入任务的当前运行状态。
    **取值范围：**
    - PENDING: 等待中
    - RUNNING: 运行中
    - SUCCESS: 成功
    - FAILED: 失败
  import_tasks.[N].progress
    string    **参数解释：**
    任务执行的百分比进度。
    **取值范围：**
    0%到100%。
  import_tasks.[N].success_count
    string    **参数解释：**
    导入成功的条目数量。
    **取值范围：**
    大于等于0的整数字符串。
  import_tasks.[N].total_count
    string    **参数解释：**
    本次导入任务涉及的总数据条目数量。
    **取值范围：**
    0-100的整数字符串。
  import_tasks.[N].error_detail
    string    **参数解释：**
    当任务状态为 FAILED 时，记录的详细错误信息或异常堆栈。
    **取值范围：**
    任意描述性字符串。
  import_tasks.[N].created_at
    string    **参数解释：**
    导入任务的发起时间。
    **取值范围：**
    UTC时间格式字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "import_tasks": [
    {
      "created_at": "2024-01-15T10:30:00Z",
      "error_detail": "error",
      "progress": "50%",
      "status": "RUNNING",
      "success_count": "10",
      "task_id": "550e8400-e29b-41d4-a716-446655440001",
      "total_count": "1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
