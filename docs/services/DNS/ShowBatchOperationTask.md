# ShowBatchOperationTask

查询批量操作任务，分页返回失败条目。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/batch-operation-tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    批量操作任务的ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --error_item_limit
    optional    integer    query    **参数解释：**
    分页查询时配置每页返回的失败条目个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~500。
    **默认取值：**
    500
  --error_item_offset
    optional    integer    query    **参数解释：**
    分页查询起始偏移量，表示从偏移量的下一个失败条目开始查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~2147483647。
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud DNS ShowBatchOperationTask --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    批量操作任务的ID。
    **取值范围：**
    不涉及。
  type
    string    **参数解释：**
    任务类型。
    **取值范围：**
    - batch_create_zone：批量添加域名
    - create：批量添加记录集
    - import_recordset：批量导入记录集
    - delete：批量删除记录集
    - batch_update_rs：批量修改记录集
    - transfer：批量转移域名
  status
    string    **参数解释：**
    任务状态。
    **取值范围：**
    - PENDING：执行中
    - DONE：已完成
  created_at
    string    **参数解释：**
    任务的创建时间。
    格式：yyyy-MM-dd HH:mm:ss。
    **取值范围：**
    不涉及。
  success_count
    integer    **参数解释：**
    批量操作成功的数量。
    **取值范围：**
    不涉及。
  error_count
    integer    **参数解释：**
    批量操作失败的数量。
    **取值范围：**
    不涉及。
  error_items.[N].item
    string    **参数解释：**
    错误记录。
    **取值范围：**
    不涉及。
  error_items.[N].error_message
    string    **参数解释：**
    错误信息。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2025-06-17T13:09:15.214",
  "error_count": 120,
  "error_items": [
    {
      "error_message": "Duplicate record set exists. (name: www.example.com., type: A, records: 192.168.10.1, 192.168.10.2).",
      "item": "www.example.com."
    }
  ],
  "id": "9a186e66977dd48f01977e021c480cac",
  "status": "DONE",
  "success_count": 1880,
  "type": "create"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
