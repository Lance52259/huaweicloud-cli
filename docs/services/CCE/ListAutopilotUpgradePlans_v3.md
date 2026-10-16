# ListAutopilotUpgradePlans

该API用于获取集群自动升级计划。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/upgradeplans`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
```

## 请求示例

```bash
hcloud CCE ListAutopilotUpgradePlans/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    API类型，固定值“List”，该值不可修改。
  apiVersion
    string    API版本，固定值“v3”，该值不可修改。
  items.kind
    string    API类型，固定值“UpgradePlan”，该值不可修改。
  items.apiVersion
    string    API版本，固定值“v3”，该值不可修改。
  items.metadata.uid
    string    **参数解释**：
    唯一id标识
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.metadata.name
    string    **参数解释**：
    资源名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.metadata.labels.{*}
    string    **参数解释**：
    资源标签，key/value对格式，接口保留字段，填写不会生效
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.metadata.annotations.{*}
    string    **参数解释**：
    资源注解，由key/value组成
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.metadata.updateTimestamp
    string    **参数解释**：
    更新时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.metadata.creationTimestamp
    string    **参数解释**：
    创建时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.spec.clusterID
    string    集群ID
  items.spec.clusterVersion
    string    当前集群版本
  items.spec.targetVersion
    string    本次集群升级的目标版本
  items.spec.notBefore
    string    自动升级计划的最早时间（UTC时间），需要早于notBeforeDeadline
  items.spec.notAfter
    string    自动升级计划的最晚时间（UTC时间）
  items.spec.notBeforeDeadline
    string    自动升级计划开始的截止时间（UTC时间）
  items.status.phase
    string    自动升级计划状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "items": [
    {
      "apiVersion": "v3",
      "kind": "UpgradePlan",
      "metadata": {
        "uid": "5ddfddfe-87db-11ec-b5e5-0255ac111914"
      },
      "spec": {
        "clusterID": "b4b9e60f-8aa2-11ee-af09-0255ac10004f",
        "clusterVersion": "v1.27.6-r0",
        "notAfter": "2025-01-06 20:00:00 +0000 UTC",
        "notBefore": "2025-01-06 16:00:00 +0000 UTC",
        "notBeforeDeadline": "2025-01-30 20:00:00 +0000 UTC",
        "targetVersion": "v1.27.9-r0"
      },
      "status": {
        "phase": "Pending"
      }
    }
  ],
  "kind": "List"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
