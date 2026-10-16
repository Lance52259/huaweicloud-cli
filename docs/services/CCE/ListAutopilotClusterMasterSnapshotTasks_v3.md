# ListAutopilotClusterMasterSnapshotTasks

获取集群备份任务详情列表

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v3.1/projects/{{project_id}}/clusters/{{cluster_id}}/operation/snapshot/tasks`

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
hcloud CCE ListAutopilotClusterMasterSnapshotTasks/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释：**
    API版本，默认为v3.1
    **约束限制：**
    不涉及
    **取值范围：**
    - v3.1
    
    **默认取值：**
    v3.1
  kind
    string    **参数解释：**
    任务类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.uid
    string    **参数解释：**
    任务的ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.creationTimestamp
    string    **参数解释：**
    任务的创建时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.updateTimestamp
    string    **参数解释：**
    任务的更新时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].kind
    string    **参数解释：**
    任务类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].apiVersion
    string    **参数解释：**
    API版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].metadata.uid
    string    **参数解释：**
    任务的ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].metadata.creationTimestamp
    string    **参数解释：**
    任务的创建时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].metadata.updateTimestamp
    string    **参数解释：**
    任务的更新时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].spec.items.[N].id
    string    **参数解释：**
    子任务ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].spec.items.[N].type
    string    **参数解释**：
    子任务类型
    **取值范围**：
    - master-backup：集群EVS备份
    - master-backup-rollback：集群EVS回滚
    **默认取值**：
    不涉及
  items.[N].spec.items.[N].status
    string    **参数解释**：
    状态
    **取值范围**：
    - Init：初始化
    - Queuing：等待
    - Running：运行中
    - Pause：暂停
    - Success：成功
    - Failed：失败
    **默认取值**：
    不涉及
  items.[N].spec.items.[N].creationTimestamp
    string    **参数解释：**
    任务创建时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].spec.items.[N].updateTimestamp
    string    **参数解释：**
    任务更新时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].spec.items.[N].message
    string    **参数解释：**
    信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.phase
    string    **参数解释：**
    任务状态
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.progress
    string    **参数解释：**
    任务进度
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.completionTime
    string    **参数解释：**
    完成时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status.latestBackupTime
    string    **参数解释：**
    最近一次备份的时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3.1",
  "items": [
    {
      "apiVersion": "v3.1",
      "kind": "SnapshotTask",
      "metadata": {
        "creationTimestamp": "2023-11-25 17:03:46.739012 +0800 CST",
        "uid": "87d326f9-46b0-486e-a4ba-1f82ec9315ed",
        "updateTimestamp": "2023-11-25 17:03:46.739027 +0800 CST"
      },
      "spec": {},
      "status": {
        "completionTime": "2023-11-25 17:03:46.739027 +0800 CST",
        "phase": "Running",
        "progress": "67"
      }
    }
  ],
  "kind": "List",
  "metadata": {},
  "status": {
    "latestBackupTime": "2023-11-25 17:03:47.980844 +0800 CST"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
