# GetAutopilotOneJob

该API用于获取指定项目下的Job详情。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v2/projects/{{project_id}}/jobs/{{job_id}}`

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
hcloud CCE GetAutopilotOneJob/v3 --cli-profile=profileName --project_id=value --job_id=value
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
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    Job
  apiVersion
    string    **参数解释**：
    API版本
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    v2
  metadata.uid
    string    **参数解释**：
    Job UUID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.creationTimestamp
    string    **参数解释**：
    Job 创建时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.updateTimestamp
    string    **参数解释**：
    Job 最后更新时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.type
    string    **参数解释**：
    Job 类型
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.clusteruid
    string    **参数解释**：
    集群ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.resourceid
    string    **参数解释**：
    资源ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.resourcename
    string    **参数解释**：
    资源名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendparam.{*}
    string    **参数解释**：
    Job的扩容参数
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.status
    string    **参数解释**：
    Job的状态
    **约束限制**：
    不涉及
    **取值范围**：
    - Initializing：未执行
    - Running：执行中
    - Failed：执行失败
    - Success：执行成功
    
    **默认取值**：
    不涉及
  status.reason
    string    **参数解释**：
    Job执行失败的原因
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.completionTime
    string    **参数解释**：
    Job完成时间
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
  "apiVersion": "v2",
  "kind": "Job",
  "metadata": {
    "creationTimestamp": "2025-09-02 10:23:38.987955 +0000 UTC",
    "uid": "e43c6f3b-87e6-11f0-be88-0255ac10003f",
    "updateTimestamp": "2025-09-02 11:26:03.218087 +0000 UTC"
  },
  "spec": {
    "clusteruid": "7ec8b73d-83db-11f0-8baa-0255ac10003e",
    "extendparam": {
      "claimrollback": "true",
      "node.zone": "cn-north-7c",
      "nodepooluid": "",
      "orderID": "CS25090218238EI5V",
      "v3-scaleup": "true"
    },
    "resourceid": "3b4410fa-87e6-11f0-be88-0255ac10003f",
    "resourcename": "node-iv28j9",
    "type": "ScaleupCluster"
  },
  "status": {
    "completionTime": "2025-09-02 11:26:03.218087 +0000 UTC",
    "reason": "Something bad happened at server, recycle resource",
    "status": "Failed"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
