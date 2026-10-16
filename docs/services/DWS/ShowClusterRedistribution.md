# ShowClusterRedistribution

该接口用于查看当前集群的重分布模式、重分布进度、数据表重分布详情等监控信息。
查看重分布详情功能DWS 2.0 8.1.1.200及以上集群版本支持，其中数据表重分布进度详情仅DWS 2.0 8.2.1及以上集群版本支持。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/redistribution`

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
  --db_name
    optional    string    query    **参数解释**：
    数据库名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --limit
    optional    integer    query    **参数解释**：
    分页查询，每页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0
    **默认取值**：
    0
  --table_name
    optional    string    query    **参数解释**：
    表名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --type
    optional    string    query    **参数解释**：
    类型，取值来自public.pgxc_redistb表的redistributed字段。多个可用逗号分割。
    **约束限制**：
    不涉及。
    **取值范围**：
    i：重分布中；
    y：已完成；
    n：未开始；
    **默认取值**：
    null，即不过滤。
```

## 请求示例

1. 执行 `hcloud DWS ShowClusterRedistribution --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ShowClusterRedistribution --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1,
    "table_name": "value",
    "type": "value"
  }
}
```

```bash
hcloud DWS ShowClusterRedistribution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  redis_info.id
    string    **参数解释**：
    重分布信息ID。
    **取值范围**：
    不涉及。
  redis_info.cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    不涉及。
  redis_info.start_time
    string    **参数解释**：
    开始时间。
    **取值范围**：
    不涉及。
  redis_info.end_time
    string    **参数解释**：
    结束时间。
    **取值范围**：
    不涉及。
  redis_info.status
    string    **参数解释**：
    状态。
    **取值范围**：
    - PREPARE：准备。
    - RUNNING：运行中。
    - WAITING：等待中。
    - PAUSE：已暂停。
    - PAUSING：暂停中。
    - SUCCESS：成功。
    - FAIL：失败。
  redis_info.redis_conf.redis_mode
    string    **参数解释**：
    重分布模式。
    **取值范围**：
    online|offline。
  redis_info.redis_conf.schedule_conf.schedule_start
    string    **参数解释**：
    调度开始时间。
    **取值范围**：
    不涉及。
  redis_info.redis_conf.schedule_conf.schedule_end
    string    **参数解释**：
    调度结束时间。
    **取值范围**：
    不涉及。
  redis_info.redis_conf.schedule_conf.schedule_type
    string    **参数解释**：
    调度类型。
    **取值范围**：
    - timeRange：时间范围。
  redis_info.redis_conf.schedule_conf.schedule_date.[N]
    array<integer>    **参数解释**：
    调度日期。
    **取值范围**：
    不涉及。
  redis_info.redis_conf.schedule_conf.schedule_time.[N]
    array<string>    **参数解释**：
    调度时间列表。
    **取值范围**：
    不涉及。
  redis_info.redis_conf.parallel_jobs
    integer    **参数解释**：
    重分布并发数。
    **取值范围**：
    1~200。
  redis_info.redis_conf.parallel_job
    integer    **参数解释**：
    重分布并发数，已经废弃。
    **取值范围**：
    1~200。
  redis_info.redis_conf.priority_policy
    string    **参数解释**：
    优先级策略。
    **取值范围**：
    large：优先对大表进行重分布。
    small：优先对小表进行重分布。
    default：默认顺序进行重分布。
  redis_info.redis_conf.bucket_split_info.current_dn_num
    integer    **参数解释**：
    当前DN数。
    **取值范围**：
    不涉及。
  redis_info.redis_conf.bucket_split_info.after_scale_out_dn_num
    integer    **参数解释**：
    扩容后DN数。
    **取值范围**：
    不涉及。
  redis_info.redis_conf.bucket_split_info.current_bucket_num
    integer    **参数解释**：
    当前bucket数。
    **取值范围**：
    不涉及。
  redis_info.redis_conf.bucket_split_info.after_scale_out_bucket_num
    integer    **参数解释**：
    扩容后bucket数。
    **取值范围**：
    不涉及。
  redis_info.redis_conf.bucket_split_info.is_bucket_split
    boolean    **参数解释**：
    扩容是否涉及bucket分裂。
    **取值范围**：
    不涉及。
  redis_info.redis_conf.bucket_split_info.bucket_tilt_rate
    string    **参数解释**：
    bucket DN倾斜率，用于衡量bucket在DN节点上不均衡程度。
    **取值范围**：
    不涉及。
  redis_info.redis_conf.bucket_split_info.after_scale_out_bucket_tilt_rate
    string    **参数解释**：
    扩容后 bucket DN倾斜率，用于衡量扩容后bucket在DN节点上不均衡程度。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.bytes_done
    integer    **参数解释**：
    已完成字节数。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.byte_left
    integer    **参数解释**：
    剩余字节数。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.tables_done
    integer    **参数解释**：
    完成表数量。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.tables_left
    integer    **参数解释**：
    剩余表数量。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.table_progress
    integer    **参数解释**：
    表重分布进度。
    **取值范围**：
    1~100。
  redis_info.redis_progress.total_progress
    integer    **参数解释**：
    总进度。
    **取值范围**：
    1~100。
  redis_info.redis_progress.redis_rate
    string    **参数解释**：
    重分布速度。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.estimated_time
    string    **参数解释**：
    预估时间。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.completed
    boolean    **参数解释**：
    是否已完成。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.initialed
    boolean    **参数解释**：
    是否完成初始化。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.fail_count
    integer    **参数解释**：
    失败次数。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.redistributing
    boolean    **参数解释**：
    cm_ctl查询的重分布结果。
    **取值范围**：
    不涉及。
  redis_info.redis_progress.status
    string    **参数解释**：
    状态。
    **取值范围**：
    - PREPARE：准备。
    - RUNNING：运行中。
    - WAITING：等待中。
    - PAUSE：已暂停。
    - PAUSING：暂停中。
    - SUCCESS：成功。
    - FAIL：失败。
  redis_info.redis_progress.pause_by_user
    boolean    **参数解释**：
    是否用户暂停。
    **取值范围**：
    不涉及。
  redis_info.redis_table_detail.data.[N].table_name
    string    **参数解释**：
    表名。
    **取值范围**：
    不涉及。
  redis_info.redis_table_detail.data.[N].id
    integer    **参数解释**：
    表唯一id。
    **取值范围**：
    不涉及。
  redis_info.redis_table_detail.data.[N].schema_name
    string    **参数解释**：
    schema名。
    **取值范围**：
    不涉及。
  redis_info.redis_table_detail.data.[N].logical_cluster_name
    string    **参数解释**：
    逻辑集群名。
    **取值范围**：
    不涉及。
  redis_info.redis_table_detail.data.[N].size
    integer    **参数解释**：
    表大小。
    **取值范围**：
    不涉及。
  redis_info.redis_table_detail.data.[N].status
    string    **参数解释**：
    重分布类型。
    **取值范围**：
    i：重分布中；
    y：重分布完成；
    n：未开始。
  redis_info.redis_table_detail.total
    integer    **参数解释**：
    重分布表张数。
    **取值范围**：
    不涉及。
  schedule_mode
    boolean    **参数解释**：
    调度模式。
    **取值范围**：
    false：非调度模式；true：调度模式。
  pause_enable
    boolean    **参数解释**：
    是否允许暂停。
    **取值范围**：
    false：不允许暂停；true：允许暂停。
  recover_enable
    boolean    **参数解释**：
    是否允许恢复。
    **取值范围**：
    false：不允许恢复；true：允许恢复。
  retry_enable
    boolean    **参数解释**：
    是否允许重试。
    **取值范围**：
    false：不允许重试；true：允许重试。
  update_enable
    boolean    **参数解释**：
    是否允许更新。
    **取值范围**：
    false：不允许更新；true：允许更新，该参数仅仅适用于调度模式。
  control_enable
    boolean    **参数解释**：
    是否允许控制。
    **取值范围**：
    false：不允许控制；true：允许控制，该参数仅仅适用于调度模式。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "control_enable": false,
  "pause_enable": false,
  "recover_enable": true,
  "redis_info": {
    "cluster_id": "37e6956b-17dd-4aef-980d-8ebd9c29f887",
    "end_time": "",
    "id": "1e1006ae-5243-4989-9452-c0217ad08776",
    "redis_conf": {
      "bucket_split_info": {
        "after_scale_out_bucket_num": 32,
        "after_scale_out_bucket_tilt_rate": "16.67%",
        "after_scale_out_dn_num": 6,
        "bucket_tilt_rate": "9.09%",
        "current_bucket_num": 32,
        "current_dn_num": 3,
        "is_bucket_split": false
      },
      "parallel_jobs": 4,
      "priority_policy": "default",
      "redis_mode": "online",
      "schedule_conf": null
    },
    "redis_progress": {
      "byte_left": 0,
      "bytes_done": 7219200,
      "completed": false,
      "estimated_time": "00:12:06",
      "fail_count": 0,
      "initialed": true,
      "pause_by_user": false,
      "redis_rate": "21 MB/s",
      "redistributing": true,
      "status": "FAIL",
      "table_progress": 29,
      "tables_done": 95,
      "tables_left": 230,
      "total_progress": 31
    },
    "redis_table_detail": {
      "data": [
        {
          "id": 2147492808,
          "logical_cluster_name": "v3_logical",
          "schema_name": "public",
          "size": 77815808,
          "status": "i",
          "table_name": "test_69"
        },
        {
          "id": 2147493123,
          "logical_cluster_name": "v3_logical",
          "schema_name": "public",
          "size": 77815808,
          "status": "i",
          "table_name": "test_171"
        },
        {
          "id": 2147493327,
          "logical_cluster_name": "v3_logical",
          "schema_name": "public",
          "size": 77815808,
          "status": "i",
          "table_name": "test_236"
        }
      ],
      "total": 3
    },
    "start_time": "2025-05-15 14:04:00",
    "status": "PAUSE"
  },
  "retry_enable": false,
  "schedule_mode": false,
  "update_enable": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
