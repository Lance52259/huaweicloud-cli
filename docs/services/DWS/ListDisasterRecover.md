# ListDisasterRecover

该接口用于查询容灾列表。
仅支持DWS 2.0集群。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/disaster-recoveries`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    **参数解释**：
    容灾ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --primary_cluster_id
    optional    string    query    **参数解释**：
    主集群ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --standby_cluster_id
    optional    string    query    **参数解释**：
    备集群ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListDisasterRecover --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disaster_recovery.[N].id
    string    **参数解释**：
    容灾ID。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].status
    string    **参数解释**：
    状态。
    **取值范围**：
    - creating，容灾创建中。
    - create_failed，容灾创建失败。
    - unstart，容灾未启动。
    - starting，容灾启动中。
    - start_failed，容灾启动失败。
    - running，容灾运行中。
    - stopping，容灾停止中。
    - stop_failed，容灾停止失败。
    - switchovering，灾备切换中。
    - abnormal，容灾异常。
    - deleting，容灾删除中。
    - deleted，容灾已删除。
  disaster_recovery.[N].name
    string    **参数解释**：
    名称。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].dr_type
    string    **参数解释**：
    容灾类型。
    **取值范围**：
    - az，跨az容灾。
    - region，跨region容灾。
  disaster_recovery.[N].primary_cluster_id
    string    **参数解释**：
    主集群ID。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].primary_cluster_name
    string    **参数解释**：
    主集群名称。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].standby_cluster_id
    string    **参数解释**：
    备集群ID。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].standby_cluster_name
    string    **参数解释**：
    备集群名称。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].primary_cluster_role
    string    **参数解释**：
    主集群角色。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].standby_cluster_role
    string    **参数解释**：
    备集群角色。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].primary_cluster_status
    string    **参数解释**：
    主集群状态。
    **取值范围**：
    - backuping，备份运行中。
    - restoring，恢复运行中。
    - stopped，集群已停止。
    - waiting，容灾运行中。
    - abnormal，容灾异常。
    - drDeleted，容灾已删除。
  disaster_recovery.[N].standby_cluster_status
    string    **参数解释**：
    备集群状态。
    **取值范围**：
    - backuping，备份运行中。
    - restoring，恢复运行中。
    - stopped，集群已停止。
    - waiting，容灾运行中。
    - abnormal，容灾异常。
    - drDeleted，容灾已删除。
  disaster_recovery.[N].primary_cluster_region
    string    **参数解释**：
    主集群region。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].standby_cluster_region
    string    **参数解释**：
    备集群region。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].primary_cluster_project_id
    string    **参数解释**：
    主集群项目ID。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].standby_cluster_project_id
    string    **参数解释**：
    备集群项目ID。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].last_disaster_time
    string    **参数解释**：
    最近同步时间。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].start_time
    string    **参数解释**：
    启动时间。
    **取值范围**：
    不涉及。
  disaster_recovery.[N].create_time
    string    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disaster_recovery": [
    {
      "create_time": "2022-10-26T12:04:10",
      "dr_type": "az",
      "id": "9956ee8a-2f5b-4d76-8c18-4115e2393433",
      "last_disaster_time": "2022-10-28T02:34:16",
      "name": "test-dr-1026-3",
      "primary_cluster_id": "f6dc1f82-8d66-4750-a5d2-569d3f72cf61",
      "primary_cluster_name": "dr_2",
      "primary_cluster_project_id": "0536cdee2200d5912f7cc00b877980f1",
      "primary_cluster_region": "cn-north-7",
      "primary_cluster_role": "primary",
      "primary_cluster_status": "waiting",
      "standby_cluster_id": "fb34f3f3-f86a-446b-9f2f-e0581ba55e73",
      "standby_cluster_name": "dr_1",
      "standby_cluster_project_id": "0536cdee2200d5912f7cc00b877980f1",
      "standby_cluster_region": "cn-north-7",
      "standby_cluster_role": "standby",
      "standby_cluster_status": "waiting",
      "start_time": null,
      "status": "stop_failed"
    },
    {
      "create_time": "2022-10-31T06:17:00",
      "dr_type": "az",
      "id": "a85dee93-cd49-4c52-a44b-c50b24f6caae",
      "last_disaster_time": null,
      "name": "test_dis",
      "primary_cluster_id": "3ef5daaa-d017-4354-80b3-8a69caf2e094",
      "primary_cluster_name": "t1031_02",
      "primary_cluster_project_id": "0536cdee2200d5912f7cc00b877980f1",
      "primary_cluster_region": "cn-north-7",
      "primary_cluster_role": "primary",
      "primary_cluster_status": null,
      "standby_cluster_id": "a07cb2f7-b17e-4d95-923b-a33d0c884d37",
      "standby_cluster_name": "t1028_02",
      "standby_cluster_project_id": "0536cdee2200d5912f7cc00b877980f1",
      "standby_cluster_region": "cn-north-7",
      "standby_cluster_role": "standby",
      "standby_cluster_status": null,
      "start_time": null,
      "status": "creating"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
