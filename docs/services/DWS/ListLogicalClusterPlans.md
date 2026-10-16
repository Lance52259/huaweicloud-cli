# ListLogicalClusterPlans

查询逻辑集群定时增删计划。定时增删计划业务支持最多保存20条数据，接口最大返回20条数据。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/logical-cluster-plans`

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
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListLogicalClusterPlans --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  plans.[N].id
    string    **参数解释**：
    增删逻辑集群计划ID。
    **取值范围**：
    不涉及。
  plans.[N].logical_cluster_name
    string    **参数解释**：
    逻辑集群名字。
    **取值范围**：
    不涉及。
  plans.[N].node_num
    integer    **参数解释**：
    逻辑集群节点个数。
    **取值范围**：
    不涉及。
  plans.[N].plan_type
    string    **参数解释**：
    逻辑集群增删计划类型，取值范围为 (once|periodicity)，表示单次或周期性。
    **取值范围**：
    不涉及。
  plans.[N].status
    string    **参数解释**：
    逻辑集群增删计划状态。
    **取值范围**：
    - running：运行中。
    - waiting：等待中。
    - deleted：已删除。
    - finished：已完成。
    - disabled：已禁用。
    - failed：失败。
  plans.[N].start_time
    string    **参数解释**：
    逻辑集群增删计划开始时间。
    **取值范围**：
    不涉及。
  plans.[N].end_time
    string    **参数解释**：
    逻辑集群增删计划结束时间。
    **取值范围**：
    不涉及。
  plans.[N].update_time
    string    **参数解释**：
    逻辑集群增删计划更新时间。
    **取值范围**：
    不涉及。
  plans.[N].user
    string    **参数解释**：
    逻辑集群增删计划绑定的用户。
    **取值范围**：
    不涉及。
  plans.[N].actions.[N].next_fire_time
    string    **参数解释**：
    下一次触发时间。
    **取值范围**：
    不涉及。
  plans.[N].actions.[N].failed_reason
    string    **参数解释**：
    失败原因。
    **取值范围**：
    不涉及。
  plans.[N].actions.[N].id
    string    **参数解释**：
    任务ID。
    **取值范围**：
    不涉及。
  plans.[N].actions.[N].type
    string    **参数解释**：
    类型。
    **取值范围**：
    create：创建
    delete：删除
  plans.[N].actions.[N].strategy
    string    **参数解释**：
    周期信息。Cron表达式：如"0 0 0 ? * 3"，或Unix毫秒时间戳。
    **取值范围**：
    不涉及。
  plans.[N].actions.[N].status
    string    **参数解释**：
    任务状态。
    **取值范围**：
    - running：运行中。
    - waiting：等待中。
    - deleted：已删除。
    - finished：已完成。
    - disabled：已禁用。
    - failed：失败。
  plans.[N].actions.[N].pre_fire_time
    string    **参数解释**：
    上一次触发时间。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "plans": [
    {
      "actions": [
        {
          "failed_reason": null,
          "id": "b33f5783-8d9c-4ec6-9249-ccfd9186d105",
          "next_fire_time": null,
          "pre_fire_time": null,
          "strategy": "1740134866526",
          "type": "create"
        }
      ],
      "end_time": "2025-02-21T11:03:38Z",
      "id": "5f70f6ba-4683-4cae-a5e6-3b05a310f6f9",
      "logical_cluster_name": "LC_0221_02",
      "node_num": 3,
      "plan_type": "once",
      "start_time": "2025-02-21T10:47:48Z",
      "status": "finished",
      "update_time": "2025-02-21T11:03:38Z",
      "user": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
