# ShowAutopilotJob

该API用于获取任务信息。通过某一任务请求下发后返回的jobID来查询指定任务的进度。
> - 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径
> - 该接口通常使用场景为：
>   - 创建、删除集群时，查询相应任务的进度。
>   - 创建、删除节点时，查询相应任务的进度。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v3/projects/{{project_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：
    任务ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CCE ShowAutopilotJob/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释**：
    API类型
    **约束限制**：
    该值不可修改
    **取值范围**：
    不涉及
    **默认取值**：
    Job
  apiVersion
    string    **参数解释**：
    API版本
    **约束限制**：
    该值不可修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  metadata.uid
    string    **参数解释**：
    任务的ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.creationTimestamp
    string    **参数解释**：
    任务的创建时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.updateTimestamp
    string    **参数解释**：
    任务的更新时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.type
    string    **参数解释**：
    任务的类型。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.clusterUID
    string    **参数解释**：
    任务所在的集群的ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.resourceID
    string    **参数解释**：
    任务操作的资源ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.resourceName
    string    **参数解释**：
    任务操作的资源名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.{*}
    string    **参数解释**：
    扩展参数
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.phase
    string    **参数解释**：
    任务的状态
    **约束限制**：
    不涉及
    **取值范围**：
    - Initializing：初始化
    - Running：运行中
    - Failed：失败
    - Success：成功
    
    **默认取值**：
    不涉及
  status.reason
    string    **参数解释**：
    任务变为当前状态的原因
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "kind": "Job",
  "metadata": {
    "creationTimestamp": "2018-08-02 08:12:40.672772389 +0000 UTC",
    "uid": "354331b2c-229a-11e8-9c75-0255ac100ceb",
    "updateTimestamp": "2018-08-02 08:21:50.478108569 +0000 UTC"
  },
  "spec": {
    "clusterUID": "4d1ecb2c-229a-11e8-9c75-0255ac100ceb",
    "extendParam": {
      "serverID": "bc467e3a-2338-11e8-825b-0255ac100c13"
    },
    "resourceID": "6f4dcb2c-229a-11e8-9c75-0255ac100ceb",
    "resourceName": "cluster-name",
    "subJobs": [
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2018-08-02 03:52:34.615819618 +0000 UTC",
          "uid": "fd474fab-9606-11e8-baa9-0255ac10215d",
          "updateTimestamp": "2018-08-02 04:05:29.196243031 +0000 UTC"
        },
        "spec": {
          "clusterUID": "fcc72de0-9606-11e8-baa8-0255ac10215d",
          "extendParam": {
            "serverID": "fd3b4ac0-9606-11e8-baa8-0255ac10215d"
          },
          "resourceID": "fd3b4ac0-9606-11e8-baa8-0255ac10215d",
          "type": "InstallMaster"
        },
        "status": {
          "phase": "Success"
        }
      },
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2018-08-02 03:52:33.859150791 +0000 UTC",
          "uid": "fd474f82-9606-11e8-baa8-0255ac10215d",
          "updateTimestamp": "2018-08-02 03:52:34.615655429 +0000 UTC"
        },
        "spec": {
          "clusterUID": "fcc72de0-9606-11e8-baa8-0255ac10215d",
          "type": "CreatePSMCert"
        },
        "status": {
          "phase": "Success"
        }
      }
    ],
    "type": "CreateCluster"
  },
  "status": {
    "phase": "Running",
    "reason": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
