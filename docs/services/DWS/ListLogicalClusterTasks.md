# ListLogicalClusterTasks

查询逻辑集群任务信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/logical-clusters/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    10
  --logical_cluster_name
    optional    string    query    **参数解释**：
    集群名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --order
    optional    string    query    **参数解释**：
    排序：升序/降序。
    **约束限制**：
    不涉及。
    **取值范围**：
    ASC：表示按升序排序。
    DESC：表示按降序排序。
    **默认取值**：
    不涉及。
  --order_by
    optional    string    query    **参数解释**：
    排序字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --type
    optional    string    query    **参数解释**：
    类型。
    **取值范围**：
    - Switch：物理集群转逻辑集群。
    - Create：创建。
    - Expand：从弹性池中扩容。
    - Restart：重启。
    - Delete：删除。
    - Shrink：缩容到弹性池中。
    - Grow：外部扩容
    - Start：开机
    - Stop：停机
    - ShrinkElasticGroup：从弹性池中缩容。
    - elasticExpand：自动弹性扩容。
```

## 请求示例

1. 执行 `hcloud DWS ListLogicalClusterTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListLogicalClusterTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "logical_cluster_name": "value",
    "offset": 1,
    "order": "value",
    "order_by": "value",
    "type": "value"
  }
}
```

```bash
hcloud DWS ListLogicalClusterTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  logical_cluster_tasks.[N].type
    string    **参数解释**：
    任务类型。
    **取值范围**：
    不涉及。
  logical_cluster_tasks.[N].logical_cluster_name
    string    **参数解释**：
    逻辑集群名称。
    **取值范围**：
    不涉及。
  logical_cluster_tasks.[N].start_time
    string    **参数解释**：
    任务开始时间。
    **取值范围**：
    不涉及。
  logical_cluster_tasks.[N].end_time
    string    **参数解释**：
    任务结束时间。
    **取值范围**：
    不涉及。
  logical_cluster_tasks.[N].result
    string    **参数解释**：
    任务执行结果。
    **取值范围**：
    不涉及。
  logical_cluster_tasks.[N].log
    string    **参数解释**：
    任务执行日志。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    逻辑集群任务总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "logical_cluster_tasks": [
    {
      "end_time": "2023-06-05T02:11:50Z",
      "log": "Expand from outside success",
      "logical_cluster_name": "elastic_group",
      "result": "success",
      "start_time": "2023-06-05T01:58:43Z",
      "type": "Grow"
    },
    {
      "end_time": "2023-06-21T08:36:14Z",
      "log": "list index out of range\\nChecking whether the reentry command is consistent with the previous command.",
      "logical_cluster_name": "test_logical",
      "result": "failed",
      "start_time": "2023-06-21T08:35:58Z",
      "type": "Create"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
