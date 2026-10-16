# UpgradeAutopilotWorkFlowUpdate

该API用于更新指定集群升级引导任务状态，当前仅适用于取消升级流程
调用该API时升级流程引导任务状态不能为进行中(running) 已完成(success) 已取消(cancel),升级子任务状态不能为running(进行中) init(已初始化) pause(任务被暂停) queue(队列中)

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`PATCH /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/upgradeworkflows/{{upgrade_workflow_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --upgrade_workflow_id
    required    string    path    **参数解释：**
    集群升级任务引导流程ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --status.phase
    optional    string    body    **参数解释：**
    集群升级流程的执行状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：表示该升级流程中还未有任何任务开始运行
    - Running：表示该升级流程中已有任务开始执行
    - Pending：表示该升级流程中有任务执行失败
    - Success：表示该升级流程中所有任务都已执行成功
    - Cancel：表示该升级流程已被取消
    
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CCE UpgradeAutopilotWorkFlowUpdate/v3 --cli-profile=profileName --project_id=value --cluster_id=value --upgrade_workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释：**
    API类型，固定值"WorkFlowTask"，该值不可修改。
    **约束限制：**
    固定值
    **取值范围：**
    - WorkFlowTask
    
    **默认取值：**
    WorkFlowTask
  apiVersion
    string    **参数解释：**
    API版本，固定值"v3"，该值不可修改。
    **约束限制：**
    固定值
    **取值范围：**
    - v3
    
    **默认取值：**
    v3
  metadata.uid
    string    **参数解释**：
    唯一id标识
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.name
    string    **参数解释**：
    资源名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.labels.{*}
    string    **参数解释**：
    资源标签，key/value对格式，接口保留字段，填写不会生效
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.annotations.{*}
    string    **参数解释**：
    资源注解，由key/value组成
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.updateTimestamp
    string    **参数解释**：
    更新时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.creationTimestamp
    string    **参数解释**：
    创建时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.clusterID
    string    **参数解释：**
    集群ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.clusterVersion
    string    **参数解释：**
    当前集群版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.targetVersion
    string    **参数解释：**
    本次集群升级的目标版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status.phase
    string    **参数解释：**
    集群升级流程的执行状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：表示该升级流程中还未有任何任务开始运行
    - Running：表示该升级流程中已有任务开始执行
    - Pending：表示该升级流程中有任务执行失败
    - Success：表示该升级流程中所有任务都已执行成功
    - Cancel：表示该升级流程已被取消
    
    **默认取值：**
    不涉及
  status.pointStatuses.[N].taskType
    string    **参数解释：**
    集群升级任务类型
    **约束限制：**
    不涉及
    **取值范围：**
    - Cluster：集群升级任务
    - PreCheck：集群升级预检查任务
    - Rollback：集群升级回归任务
    - Snapshot：集群升级快照任务
    - PostCheck：集群升级后检查任务
    
    **默认取值：**
    不涉及
  status.pointStatuses.[N].taskID
    string    **参数解释：**
    升级任务项ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status.pointStatuses.[N].status
    string    **参数解释：**
    集群升级状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：任务初始状态
    - Queuing：任务已进入执行队列
    - Running：任务开始执行
    - Success：任务执行成功
    - Failed：任务执行失败
    
    **默认取值：**
    不涉及
  status.pointStatuses.[N].startTimeStamp
    string    **参数解释：**
    升级任务开始时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status.pointStatuses.[N].endTimeStamp
    string    **参数解释：**
    升级任务结束时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status.pointStatuses.[N].expireTimeStamp
    string    **参数解释：**
    升级任务过期时间（当前仅升级前检查任务适用）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status.lineStatuses.[N].startPoint.taskType
    string    **参数解释：**
    集群升级任务类型
    **约束限制：**
    不涉及
    **取值范围：**
    - Cluster：集群升级任务
    - PreCheck：集群升级预检查任务
    - Rollback：集群升级回归任务
    - Snapshot：集群升级快照任务
    - PostCheck：集群升级后检查任务
    
    **默认取值：**
    不涉及
  status.lineStatuses.[N].endPoint.taskType
    string    **参数解释：**
    集群升级任务类型
    **约束限制：**
    不涉及
    **取值范围：**
    - Cluster：集群升级任务
    - PreCheck：集群升级预检查任务
    - Rollback：集群升级回归任务
    - Snapshot：集群升级快照任务
    - PostCheck：集群升级后检查任务
    
    **默认取值：**
    不涉及
  status.lineStatuses.[N].critical
    boolean    **参数解释：**
    表示是否为关键线路（关键线路未执行无法取消升级流程）
    **约束限制：**
    不涉及
    **取值范围：**
    - true：是关键线路
    - false：非关键线路
    
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "kind": "WorkFlowTask",
  "metadata": {
    "creationTimestamp": "2023-11-25 06:32:34.923248 +0000 UTC",
    "uid": "c271e39e-1a6e-4d3d-8fa8-2a36329c68d1",
    "updateTimestamp": "2023-11-25 07:49:30.281911 +0000 UTC"
  },
  "spec": {
    "clusterID": "b4b9e60f-8aa2-11ee-af09-0255ac10004f",
    "clusterVersion": "v1.17.17-r0",
    "targetVersion": "v1.19.16-r80"
  },
  "status": {
    "lineStatuses": [
      {
        "endPoint": {
          "taskType": "Cluster"
        },
        "startPoint": {
          "taskType": "PreCheck"
        }
      },
      {
        "endPoint": {
          "taskType": "PostCheck"
        },
        "startPoint": {
          "taskType": "Cluster"
        }
      }
    ],
    "phase": "Cancel",
    "pointStatuses": [
      {
        "endTimeStamp": "2023-11-25 07:21:05.518966 +0000 UTC",
        "expireTimeStamp": "2023-11-25 08:21:05.518966 +0000 UTC",
        "startTimeStamp": "2023-11-25 07:20:04.592972 +0000 UTC",
        "status": "Success",
        "taskID": "f61e008c-1600-41c0-9bde-121de5a30660",
        "taskType": "PreCheck"
      },
      {
        "taskType": "Snapshot"
      },
      {
        "endTimeStamp": "2023-11-25 07:58:35.507243 +0000 UTC",
        "startTimeStamp": "2023-11-25 07:49:30.283459 +0000 UTC",
        "status": "Failed",
        "taskID": "6d799ff6-3afe-4242-80b4-6f0a0fa746cb",
        "taskType": "Cluster"
      },
      {
        "taskType": "PostCheck"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
