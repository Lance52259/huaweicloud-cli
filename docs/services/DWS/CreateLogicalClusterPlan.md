# CreateLogicalClusterPlan

添加逻辑集群定时增删计划。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/logical-cluster-plans`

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
  --actions.[N].type
    required    string    body    **参数解释**：
    定时增删计划行为类型，取值范围为（create|delete）。
    **约束限制**：
    不涉及。
    **取值范围**：
    create：创建
    delete：删除
    **默认取值**：
    不涉及。
  --plan_type
    required    string    body    **参数解释**：
    计划类型，取值范围为(once|periodicity)。
    **约束限制**：
    不涉及。
    **取值范围**：
    once：一次性计划
    periodicity：周期性计划
    **默认取值**：
    不涉及。
  --actions.[N].strategy
    optional    string    body    **参数解释**：
    周期性定时增删计划，Cron策略表达式：如"0 0 0 ? * 3"。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --end_time
    optional    integer    body    **参数解释**：
    逻辑集群定时增删计划终止时间，时间戳格式。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --logical_cluster_name
    optional    string    body    **参数解释**：
    逻辑集群名字。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --main_logical_cluster
    optional    string    body    **参数解释**：
    逻辑集群的绑定的主逻辑集群，若绑定了用户，不能绑定主逻辑集群。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --node_num
    optional    integer    body    **参数解释**：
    逻辑集群节点的个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --start_time
    optional    integer    body    **参数解释**：
    逻辑集群定时增删计划起始时间，时间戳格式。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --user
    optional    string    body    **参数解释**：
    逻辑集群绑定的用户，若绑定了主逻辑集群，不能绑定用户。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS CreateLogicalClusterPlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateLogicalClusterPlan --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actions": [
      {
        "strategy": "value",
        "type": "value"
      }
    ],
    "end_time": 1,
    "logical_cluster_name": "value",
    "main_logical_cluster": "value",
    "node_num": 1,
    "plan_type": "value",
    "start_time": 1,
    "user": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS CreateLogicalClusterPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  plan_id
    string    **参数解释**：
    逻辑集群增删计划ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "plan_id": "03eaf309-2d91-4b28-a93c-0a45980d3192"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
