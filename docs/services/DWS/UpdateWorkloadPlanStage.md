# UpdateWorkloadPlanStage

修改资源管理计划阶段。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/clusters/{{cluster_id}}/workload/plans/{{plan_id}}/stages/{{stage_id}}`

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
  --plan_id
    required    string    path    **参数解释**：
    计划ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --stage_id
    required    string    path    **参数解释**：
    计划阶段ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --workload_plan_stage.day
    optional    string    body    **参数解释**：
    日期。
    **取值范围**：
    不涉及。
  --workload_plan_stage.end_time
    optional    string    body    **参数解释**：
    结束时间。
    **取值范围**：
    不涉及。
  --workload_plan_stage.month
    optional    string    body    **参数解释**：
    月份。
    **取值范围**：
    不涉及。
  --workload_plan_stage.queue_list.[N].queue_name
    optional    string    body    **参数解释**：
    资源池名称。
    **取值范围**：
    不涉及。
  --workload_plan_stage.queue_list.[N].queue_resources.[N].resource_description
    optional    string    body    **参数解释**：
    资源附加描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --workload_plan_stage.queue_list.[N].queue_resources.[N].resource_name
    optional    string    body    **参数解释**：
    资源名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    cpu：占用CPU时间片的百分比。
    cpu_limit：使用CPU物理核数的百分比。
    memory：指每个数据节点上可用内存资源的百分比。
    concurrency：并发数。
    shortQueryConcurrencyNum：简单语句并发数。
    weight：网络调度时权重值。
    tablespace：表空间。
    activestatements：活跃语句数。
    cpu_share：CPU共享。
    **默认取值**：
    不涉及。
  --workload_plan_stage.queue_list.[N].queue_resources.[N].resource_value
    optional    integer    body    **参数解释**：
    资源属性值。
    **约束限制**：
    不涉及。
    **取值范围**：
    根据配置不同，取值范围不同
    cpu：取值范围为1~99的整数。
    cpu_limit：取值范围为0~100的整数，0表示不限制。
    memory：取值范围为0~100的整数，0表示不管控。
    concurrency：取值范围为-1~2147483647（-1/0表示不限制）的整数。
    shortQueryConcurrencyNum：取值范围为-1~2147483647（-1/0表示不限制）的整数。
    weight：取值范围为-1~2147483647（-1表示不限制）的整数，默认配置为-1。
    **默认取值**：
    不涉及。
  --workload_plan_stage.queue_list.[N].queue_resources.[N].value_unit
    optional    string    body    **参数解释**：
    资源属性单位。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --workload_plan_stage.stage_name
    optional    string    body    **参数解释**：
    计划阶段。
    **取值范围**：
    不涉及。
  --workload_plan_stage.start_time
    optional    string    body    **参数解释**：
    开始时间。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS UpdateWorkloadPlanStage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateWorkloadPlanStage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "workload_plan_stage": {
      "day": "value",
      "end_time": "value",
      "month": "value",
      "queue_list": [
        {
          "queue_name": "value",
          "queue_resources": [
            {
              "resource_description": "value",
              "resource_name": "value",
              "resource_value": 1,
              "value_unit": "value"
            }
          ]
        }
      ],
      "stage_name": "value",
      "start_time": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "plan_id": "value",
    "project_id": "value",
    "stage_id": "value"
  }
}
```

```bash
hcloud DWS UpdateWorkloadPlanStage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workload_res_code
    integer    **参数解释**：
    结果状态码。
    **取值范围**：
    不涉及。
  workload_res_str
    string    **参数解释**：
    结果描述。
    **取值范围**：
    不涉及。
  workload_plan_stage.month
    string    **参数解释**：
    计划月份。
    **取值范围**：
    不涉及。
  workload_plan_stage.day
    string    **参数解释**：
    计划日期。
    **取值范围**：
    不涉及。
  workload_plan_stage.plan_id
    string    **参数解释**：
    计划ID。
    **取值范围**：
    不涉及。
  workload_plan_stage.stage_id
    string    **参数解释**：
    计划阶段ID。
    **取值范围**：
    不涉及。
  workload_plan_stage.stage_name
    string    **参数解释**：
    计划阶段名称。
    **取值范围**：
    不涉及。
  workload_plan_stage.start_time
    string    **参数解释**：
    计划开始时间。
    **取值范围**：
    仅时间部分，如00:00:00。
  workload_plan_stage.end_time
    string    **参数解释**：
    计划结束时间。
    **取值范围**：
    仅时间部分，如00:00:00。
  workload_plan_stage.next_valid_time
    string    **参数解释**：
    下次校验时间。
    **取值范围**：
    不涉及。
  workload_plan_stage.queue_list.[N].queue_name
    string    **参数解释**：
    资源池名称。
    **取值范围**：
    不涉及。
  workload_plan_stage.queue_list.[N].queue_resources.[N].resource_name
    string    **参数解释**：
    资源名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    cpu：占用CPU时间片的百分比。
    cpu_limit：使用CPU物理核数的百分比。
    memory：指每个数据节点上可用内存资源的百分比。
    concurrency：并发数。
    shortQueryConcurrencyNum：简单语句并发数。
    weight：网络调度时权重值。
    tablespace：表空间。
    activestatements：活跃语句数。
    cpu_share：CPU共享。
    **默认取值**：
    不涉及。
  workload_plan_stage.queue_list.[N].queue_resources.[N].resource_value
    integer    **参数解释**：
    资源属性值。
    **约束限制**：
    不涉及。
    **取值范围**：
    根据配置不同，取值范围不同
    cpu：取值范围为1~99的整数。
    cpu_limit：取值范围为0~100的整数，0表示不限制。
    memory：取值范围为0~100的整数，0表示不管控。
    concurrency：取值范围为-1~2147483647（-1/0表示不限制）的整数。
    shortQueryConcurrencyNum：取值范围为-1~2147483647（-1/0表示不限制）的整数。
    weight：取值范围为-1~2147483647（-1表示不限制）的整数，默认配置为-1。
    **默认取值**：
    不涉及。
  workload_plan_stage.queue_list.[N].queue_resources.[N].value_unit
    string    **参数解释**：
    资源属性单位。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  workload_plan_stage.queue_list.[N].queue_resources.[N].resource_description
    string    **参数解释**：
    资源附加描述。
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
  "workload_plan_stage": {
    "day": "1",
    "end_time": "23:59:59",
    "month": "1",
    "next_valid_time": "2024-01-01 00:00:00",
    "plan_id": "dde42d0c-38f7-4592-841d-5a16c5512408",
    "queue_list": [
      {
        "queue_name": "test_1",
        "queue_resources": [
          {
            "resource_name": "cpu",
            "resource_value": 80
          },
          {
            "resource_name": "cpu_limit",
            "resource_value": 0
          },
          {
            "resource_name": "memory",
            "resource_value": 0
          },
          {
            "resource_name": "concurrency",
            "resource_value": 10
          },
          {
            "resource_name": "shortQueryConcurrencyNum",
            "resource_value": -1
          },
          {
            "resource_name": "weight",
            "resource_value": -1
          }
        ]
      }
    ],
    "stage_id": "00bc8bc5-c885-42e5-b205-80547d3f94c4",
    "stage_name": "stage1",
    "start_time": "00:00:00"
  },
  "workload_res_code": 0,
  "workload_res_str": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
