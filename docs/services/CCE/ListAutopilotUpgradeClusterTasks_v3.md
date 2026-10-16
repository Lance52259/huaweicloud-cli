# ListAutopilotUpgradeClusterTasks

获取集群升级任务详情列表

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/upgrade/tasks`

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
hcloud CCE ListAutopilotUpgradeClusterTasks/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释：**
    API版本，默认为v3
    **约束限制：**
    不涉及
    **取值范围：**
    - v3
    
    **默认取值：**
    v3
  kind
    string    **参数解释：**
    资源类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.uid
    string    **参数解释：**
    升级任务ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.creationTimestamp
    string    **参数解释：**
    任务创建时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.updateTimestamp
    string    **参数解释：**
    任务更新时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].apiVersion
    string    **参数解释：**
    API版本，默认为v3
    **约束限制：**
    不涉及
    **取值范围：**
    - v3
    
    **默认取值：**
    v3
  items.[N].kind
    string    **参数解释：**
    资源类型，默认为UpgradeTask
    **约束限制：**
    不涉及
    **取值范围：**
    - UpgradeTask
    
    **默认取值：**
    UpgradeTask
  items.[N].metadata.uid
    string    **参数解释：**
    升级任务ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].metadata.creationTimestamp
    string    **参数解释：**
    任务创建时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].metadata.updateTimestamp
    string    **参数解释：**
    任务更新时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].spec.version
    string    **参数解释：**
    升级前集群版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].spec.targetVersion
    string    **参数解释：**
    升级的目标集群版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].spec.items
    object    **参数解释：**
    升级任务附属信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.phase
    string    **参数解释：**
    升级任务状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：初始化
    - Queuing：等待
    - Running：运行中
    - Pause：暂停
    - Success：成功
    - Failed：失败
    
    **默认取值：**
    不涉及
  items.[N].status.progress
    string    **参数解释：**
    升级任务进度
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.completionTime
    string    **参数解释：**
    升级任务结束时间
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
  "apiVersion": "v3",
  "items": [
    {
      "apiVersion": "v3",
      "kind": "UpgradeTask",
      "metadata": {
        "creationTimestamp": "2023-11-24 16:41:12.09236 +0800 CST",
        "uid": "f40cafed-7bf1-4c3b-b619-80113b4bbb18",
        "updateTimestamp": "2023-11-24 16:44:05.634206 +0800 CST"
      },
      "spec": {
        "targetVersion": "v1.19.16-r80",
        "version": "v1.17.17-r0"
      },
      "status": {
        "completionTime": "2023-11-24 16:44:05.634206 +0800 CST",
        "phase": "Success"
      }
    },
    {
      "apiVersion": "v3",
      "kind": "UpgradeTask",
      "metadata": {
        "creationTimestamp": "2023-11-24 19:54:35.194306 +0800 CST",
        "uid": "91755b96-5fd8-4a6a-bda1-983de9055996",
        "updateTimestamp": "2023-11-24 20:14:35.194306 +0800 CST"
      },
      "spec": {
        "targetVersion": "v1.23.8-r10",
        "version": "v1.19.16-r80"
      },
      "status": {
        "completionTime": "2023-11-24 20:14:35.194306 +0800 CST",
        "phase": "Success"
      }
    }
  ],
  "kind": "List",
  "metadata": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
