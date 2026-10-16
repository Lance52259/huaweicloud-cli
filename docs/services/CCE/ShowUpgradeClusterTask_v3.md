# ShowUpgradeClusterTask

获取集群升级任务详情，任务ID由调用集群升级API后从响应体中uid字段获取。
> - 集群升级涉及多维度的组件升级操作，强烈建议统一通过CCE控制台执行交互式升级，降低集群升级过程的业务意外受损风险；
> - 当前集群升级相关接口受限开放。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/upgrade/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --task_id
    required    string    path    升级任务ID，调用集群升级API后从响应体中uid字段获取。
```

## 请求示例

```bash
hcloud CCE ShowUpgradeClusterTask/v3 --cli-profile=profileName --project_id=value --cluster_id=value --task_id=value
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
    资源类型，默认为UpgradeTask
    **约束限制：**
    不涉及
    **取值范围：**
    - UpgradeTask
    
    **默认取值：**
    UpgradeTask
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
  spec.version
    string    **参数解释：**
    升级前集群版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.targetVersion
    string    **参数解释：**
    升级的目标集群版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.items
    object    **参数解释：**
    升级任务附属信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status.phase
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
  status.progress
    string    **参数解释：**
    升级任务进度
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status.completionTime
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
  "kind": "UpgradeTask",
  "metadata": {
    "creationTimestamp": "2022-12-16 13:40:20.75671 +0800 CST",
    "uid": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
    "updateTimestamp": "2022-12-16 13:40:20.756712 +0800 CST"
  },
  "spec": {
    "items": [
      {
        "status": "Success",
        "subItems": [
          {
            "completeTimestamp": "2022-12-16 13:40:20.756712 +0800 CST",
            "creationTimestamp": "2022-12-16 13:40:20.75671 +0800 CST",
            "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
            "status": "Success",
            "type": "upgrade-limit-check",
            "updateTimestamp": "2022-12-16 13:40:20.756712 +0800 CST"
          }
        ],
        "type": "PreCheck"
      },
      {
        "status": "Success",
        "subItems": [
          {
            "completeTimestamp": "2022-12-16 13:40:20.756712 +0800 CST",
            "creationTimestamp": "2022-12-16 13:40:20.75671 +0800 CST",
            "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
            "status": "Success",
            "type": "preprocess-addon",
            "updateTimestamp": "2022-12-16 13:40:20.756712 +0800 CST"
          }
        ],
        "type": "AddonPreProcess"
      },
      {
        "status": "Running",
        "subItems": [
          {
            "completeTimestamp": "2022-12-16 13:40:20.756712 +0800 CST",
            "creationTimestamp": "2022-12-16 13:40:20.75671 +0800 CST",
            "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
            "status": "Success",
            "type": "backup",
            "updateTimestamp": "2022-12-16 13:40:20.756712 +0800 CST"
          },
          {
            "completeTimestamp": "2022-12-16 13:40:20.756712 +0800 CST",
            "creationTimestamp": "2022-12-16 13:40:20.75671 +0800 CST",
            "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
            "status": "Success",
            "type": "preupgrade",
            "updateTimestamp": "2022-12-16 13:40:20.756712 +0800 CST"
          },
          {
            "creationTimestamp": "2022-12-16 13:40:20.75671 +0800 CST",
            "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
            "status": "Running",
            "type": "install-master",
            "updateTimestamp": "2022-12-16 13:40:20.756712 +0800 CST"
          }
        ],
        "type": "ClusterUpgrade"
      },
      {
        "status": "Init",
        "subItems": [
          {
            "creationTimestamp": "0001-01-01 00:00:00 +0000 UTC",
            "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
            "status": "Init",
            "totalSubItems": 2,
            "type": "upgrade-node",
            "updateTimestamp": "2022-12-16 13:40:20.756712 +0800 CST"
          }
        ],
        "type": "NodeUpgrade"
      },
      {
        "status": "Init",
        "subItems": [
          {
            "creationTimestamp": "0001-01-01 00:00:00 +0000 UTC",
            "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
            "status": "Init",
            "type": "postprocess-addon",
            "updateTimestamp": "2022-12-16 13:40:20.756712 +0800 CST"
          }
        ],
        "type": "PostProcess"
      }
    ],
    "targetVersion": "v1.23.5-r0",
    "version": "v1.19.16-r4"
  },
  "status": {
    "completionTime": "2022-12-16 13:40:20.756712 +0800 CST",
    "phase": "Init",
    "progress": "0.00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
