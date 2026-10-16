# ListAddonPrecheckTasks

获取集群下插件检查任务结果列表


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/addons/precheck/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --addon_instance_id
    optional    string    query    **参数解释：**
    根据插件实例ID筛选结果，实例ID可以通过[获取AddonInstance列表](cce_02_0326.xml)中的items[].metadata.uid字段获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --task_id
    optional    string    query    **参数解释：**
    根据插件检查任务ID筛选结果，插件检查任务ID可以通过[批量创建插件检查任务](BatchCreateAddonPrecheck.xml)中的status.items[].metadata.taskID字段获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --type
    optional    string    query    **参数解释：**
    根据插件检查类型筛选结果
    **约束限制：**
    不涉及
    **取值范围：**
    - addonStatic: 运行中插件巡检
    - addonUpgrade: 插件升级前检查
    
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE ListAddonPrecheckTasks/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE ListAddonPrecheckTasks/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "addon_instance_id": "value",
    "task_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud CCE ListAddonPrecheckTasks/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释：**
    API类型
    **取值范围：**
    固定值"AddonCheck"
  apiVersion
    string    **参数解释：**
    API版本
    **取值范围：**
    固定值"v3"
  pageInfo.currentCount
    integer    **参数解释：**
    当前所有的插件检查任务数
    **取值范围：**
    不涉及
  items.[N].metadata.type
    string    **参数解释：**
    插件检查类型
    **取值范围：**
    - addonStatic: 运行中插件巡检
    - addonUpgrade: 插件升级前检查
  items.[N].metadata.taskID
    string    **参数解释：**
    插件检查任务ID，用于任务检查结果查询
    **取值范围：**
    不涉及
  items.[N].metadata.addonTemplateName
    string    **参数解释：**
    插件模板名称
    **取值范围：**
    cce服务提供的插件模板，可以通过[查询AddonTemplates列表](cce_02_0321.xml)中的items[].metadata.name字段获取
  items.[N].metadata.addonInstanceName
    string    **参数解释：**
    插件实例名称
    **取值范围：**
    不涉及
  items.[N].metadata.addonInstanceID
    string    **参数解释：**
    插件实例ID
    **取值范围：**
    不涉及
  items.[N].metadata.createTimeStamp
    string    **参数解释：**
    插件检查任务创建时间
    **取值范围：**
    不涉及
  items.[N].metadata.expireTimeStamp
    string    **参数解释：**
    插件检查任务超时时间，仅终态（Failed/Success）任务存在此字段
    **取值范围：**
    不涉及
  items.[N].spec.addonTargetVersion
    string    **参数解释：**
    插件升级目标版本
    **取值范围：**
    不涉及
  items.[N].status.status
    string    **参数解释：**
    插件检查状态
    **取值范围：**
    - Init: 插件检查状态，初始化
    - Running: 插件检查状态，检查中
    - Failed: 插件检查状态，检查完成有风险
    - Success: 插件检查状态，检查完成无风险
  items.[N].status.message
    string    **参数解释：**
    插件检查结果信息
    **取值范围：**
    不涉及
  items.[N].status.riskList.[N].riskName
    string    **参数解释：**
    风险项名称
    **取值范围：**
    不涉及
  items.[N].status.riskList.[N].level
    string    **参数解释：**
    风险等级
    **取值范围：**
    - Warning: 中危，允许跳过
    - Fatal: 高危，不允许跳过
  items.[N].status.riskList.[N].status
    string    **参数解释：**
    风险项检查状态
    **取值范围：**
    - Init: 风险项检查状态，初始化
    - Running: 风险项检查状态，检查中
    - Failed: 风险项检查状态，检查完成有风险
    - Success: 风险项检查状态，检查完成无风险
  items.[N].status.riskList.[N].message
    string    **参数解释：**
    风险检查结果说明
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "items": [
    {
      "metadata": {
        "addonInstanceID": "1d43577d-4b50-4723-b05b-2121f47cb219",
        "addonInstanceName": "cceaddon-coredns",
        "addonTemplateName": "coredns",
        "createTimeStamp": "2025-08-05T17:10:44.648388+08:00",
        "expireTimeStamp": "2025-08-12T17:10:44.648388+08:00",
        "taskID": "8ca259cc-553b-11e9-926f-0255ac101a31",
        "type": "addonUpgrade"
      },
      "spec": {
        "addonTargetVersion": "3.0.4"
      },
      "status": {
        "message": "Addon task check finish",
        "status": "Failed"
      }
    }
  ],
  "kind": "AddonCheck",
  "pageInfo": {
    "currentCount": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
