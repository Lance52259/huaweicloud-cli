# ShowWorkloadPlan

查询某个资源管理计划详细信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/workload/plans/{{plan_id}}`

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
```

## 请求示例

```bash
hcloud DWS ShowWorkloadPlan --cli-profile=profileName --project_id=value --cluster_id=value --plan_id=value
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
  workload_plan.status
    integer    **参数解释**：
    计划状态。
    **取值范围**：
    - 0：表示计划未执行
    - 1：表示计划执行中
  workload_plan.project_id
    string    **参数解释**：
    项目ID。
    **取值范围**：
    不涉及。
  workload_plan.cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    36位UUID。
  workload_plan.plan_id
    string    **参数解释**：
    计划ID。
    **取值范围**：
    不涉及。
  workload_plan.plan_name
    string    **参数解释**：
    计划名称。
    **取值范围**：
    不涉及。
  workload_plan.current_stage
    string    **参数解释**：
    当前计划阶段。
    **取值范围**：
    不涉及。
  workload_plan.logical_cluster_name
    string    **参数解释**：
    逻辑集群名称。
    **取值范围**：
    不涉及。
  workload_plan.stage_list.[N].month
    string    **参数解释**：
    计划月份。
    **取值范围**：
    不涉及。
  workload_plan.stage_list.[N].day
    string    **参数解释**：
    计划日期。
    **取值范围**：
    不涉及。
  workload_plan.stage_list.[N].plan_id
    string    **参数解释**：
    计划ID。
    **取值范围**：
    不涉及。
  workload_plan.stage_list.[N].stage_id
    string    **参数解释**：
    计划阶段ID。
    **取值范围**：
    不涉及。
  workload_plan.stage_list.[N].stage_name
    string    **参数解释**：
    计划阶段名称。
    **取值范围**：
    不涉及。
  workload_plan.stage_list.[N].start_time
    string    **参数解释**：
    计划开始时间。
    **取值范围**：
    仅时间部分，如00:00:00。
  workload_plan.stage_list.[N].end_time
    string    **参数解释**：
    计划结束时间。
    **取值范围**：
    仅时间部分，如00:00:00。
  workload_plan.stage_list.[N].next_valid_time
    string    **参数解释**：
    下次校验时间。
    **取值范围**：
    不涉及。
  workload_plan.stage_list.[N].queue_list.[N].queue_name
    string    **参数解释**：
    资源池名称。
    **取值范围**：
    不涉及。
  workload_plan.stage_list.[N].queue_list.[N].queue_resources.[N].resource_name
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
  workload_plan.stage_list.[N].queue_list.[N].queue_resources.[N].resource_value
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
  workload_plan.stage_list.[N].queue_list.[N].queue_resources.[N].value_unit
    string    **参数解释**：
    资源属性单位。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  workload_plan.stage_list.[N].queue_list.[N].queue_resources.[N].resource_description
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
  "workload_plan": {
    "cluster_id": "862201cd-f822-4dbc-ae3b-c7b9d080eea6",
    "current_stage": "",
    "logical_cluster_name": "",
    "plan_id": "dde42d0c-38f7-4592-841d-5a16c5512408",
    "plan_name": "plan1",
    "project_id": "0536cdee2200d5912f7cc00b877980f1",
    "stage_list": [
      {
        "day": "4",
        "end_time": "23:59:59",
        "month": "4",
        "next_valid_time": "2024-04-04 00:00:00",
        "plan_id": "dde42d0c-38f7-4592-841d-5a16c5512408",
        "queue_list": [
          {
            "queue_name": "resource1",
            "queue_resources": [
              {
                "resource_description": "Workload Queue Memory Percent",
                "resource_name": "cpu",
                "resource_value": 1,
                "value_unit": "%"
              }
            ]
          }
        ],
        "stage_id": "00bc8bc5-c885-42e5-b205-80547d3f94c4",
        "stage_name": "stage2",
        "start_time": "00:00:00"
      }
    ],
    "status": 0
  },
  "workload_res_code": 0,
  "workload_res_str": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
