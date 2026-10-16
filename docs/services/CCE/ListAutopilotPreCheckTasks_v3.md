# ListAutopilotPreCheckTasks

获取集群升级前检查任务详情列表

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/precheck/tasks`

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
hcloud CCE ListAutopilotPreCheckTasks/v3 --cli-profile=profileName --project_id=value --cluster_id=value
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
    类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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
    资源类型，默认为PreCheckTask
    **约束限制：**
    不涉及
    **取值范围：**
    - PreCheckTask
    
    **默认取值：**
    PreCheckTask
  items.[N].metadata.uid
    string    **参数解释：**
    任务ID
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
  items.[N].spec.clusterID
    string    **参数解释：**
    集群ID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].spec.clusterVersion
    string    **参数解释：**
    集群版本，请填写当前集群的补丁版本，可登录控制台在总览页面进行查看
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].spec.targetVersion
    string    **参数解释：**
    升级目标版本，如果填写大版本，则自动选择最新补丁版本
    **约束限制：**
    不涉及
    **取值范围：**
    高于集群当前版本的可用集群版本
    **默认取值：**
    不涉及
  items.[N].spec.skippedCheckItemList.[N].name
    string    **参数解释：**
    跳过检查的项目名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].spec.skippedCheckItemList.[N].resourceSelector.key
    string    **参数解释：**
    标签键值
    **约束限制：**
    不涉及
    **取值范围：**
    - node.uid：节点UID
    
    **默认取值：**
    不涉及
  items.[N].spec.skippedCheckItemList.[N].resourceSelector.values.[N]
    array<string>    标签值
  items.[N].spec.skippedCheckItemList.[N].resourceSelector.operator
    string    **参数解释：**
    标签逻辑运算符
    **约束限制：**
    不涉及
    **取值范围：**
    - In
    
    **默认取值：**
    不涉及
  items.[N].status.phase
    string    **参数解释：**
    状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：初始化
    - Running：运行中
    - Success：成功
    - Failed：失败
    - Error：错误
    
    **默认取值：**
    不涉及
  items.[N].status.expireTimeStamp
    string    **参数解释：**
    检查结果过期时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.message
    string    **参数解释：**
    信息，一般是执行错误的日志信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.phase
    string    **参数解释：**
    状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：初始化
    - Running：运行中
    - Success：成功
    - Failed：失败
    
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].name
    string    **参数解释：**
    检查项名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].kind
    string    **参数解释：**
    检查项类型
    **约束限制：**
    不涉及
    **取值范围：**
    - Exception：异常类，需要用户解决
    - Risk：风险类，用户确认后可选择跳过
    
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].group
    string    **参数解释：**
    检查项分组
    **约束限制：**
    不涉及
    **取值范围：**
    - LimitCheck：集群限制检查
    - MasterCheck：控制节点检查
    - NodeCheck：用户节点检查
    - AddonCheck：插件检查
    - ExecuteException：检查流程错误
    
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].level
    string    **参数解释：**
    检查项风险级别
    **约束限制：**
    不涉及
    **取值范围：**
    - Info：提示级别
    - Warning：风险级别
    - Fatal：严重级别
    
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].phase
    string    **参数解释：**
    状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：初始化
    - Running：运行中
    - Success：成功
    - Failed：失败
    
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].message
    string    **参数解释：**
    提示信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].package
    string    **参数解释：**
    组件名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].sourceFile
    string    **参数解释：**
    涉及文件路径。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].nodeMsg
    string    **参数解释：**
    节点信息。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].field
    string    **参数解释：**
    参数值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].operation
    string    **参数解释：**
    修改操作类型。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].originalValue
    string    **参数解释：**
    原始值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].value
    string    **参数解释：**
    当前值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].url
    string    **参数解释：**
    请求路径，如/apis/policy/v1beta1/podsecuritypolicies。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].userAgent
    string    **参数解释：**
    客户端信息。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.nodeRisks.[N].NodeID
    string    **参数解释：**
    用户节点ID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.addonRisks.[N].addonTemplateName
    string    **参数解释：**
    插件模板名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].riskSource.addonRisks.[N].alias
    string    **参数解释：**
    插件别名。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.clusterCheckStatus.itemsStatus.[N].errorCodes.[N]
    array<string>    **参数解释：**
    错误码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.phase
    string    **参数解释：**
    状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：初始化
    - Running：运行中
    - Success：成功
    - Failed：失败
    
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].name
    string    **参数解释：**
    检查项名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].kind
    string    **参数解释：**
    检查项类型
    **约束限制：**
    不涉及
    **取值范围：**
    - Exception：异常类，需要用户解决
    - Risk：风险类，用户确认后可选择跳过
    
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].group
    string    **参数解释：**
    检查项分组
    **约束限制：**
    不涉及
    **取值范围：**
    - LimitCheck：集群限制检查
    - MasterCheck：控制节点检查
    - NodeCheck：用户节点检查
    - AddonCheck：插件检查
    - ExecuteException：检查流程错误
    
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].level
    string    **参数解释：**
    检查项风险级别
    **约束限制：**
    不涉及
    **取值范围：**
    - Info：提示级别
    - Warning：风险级别
    - Fatal：严重级别
    
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].phase
    string    **参数解释：**
    状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：初始化
    - Running：运行中
    - Success：成功
    - Failed：失败
    
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].message
    string    **参数解释：**
    提示信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].package
    string    **参数解释：**
    组件名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].sourceFile
    string    **参数解释：**
    涉及文件路径。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].nodeMsg
    string    **参数解释：**
    节点信息。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].field
    string    **参数解释：**
    参数值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].operation
    string    **参数解释：**
    修改操作类型。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].originalValue
    string    **参数解释：**
    原始值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].value
    string    **参数解释：**
    当前值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].url
    string    **参数解释：**
    请求路径，如/apis/policy/v1beta1/podsecuritypolicies。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].userAgent
    string    **参数解释：**
    客户端信息。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.nodeRisks.[N].NodeID
    string    **参数解释：**
    用户节点ID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.addonRisks.[N].addonTemplateName
    string    **参数解释：**
    插件模板名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].riskSource.addonRisks.[N].alias
    string    **参数解释：**
    插件别名。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.addonCheckStatus.itemsStatus.[N].errorCodes.[N]
    array<string>    **参数解释：**
    错误码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.phase
    string    **参数解释：**
    状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：初始化
    - Running：运行中
    - Success：成功
    - Failed：失败
    
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].nodeInfo.uid
    string    **参数解释：**
    节点UID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].nodeInfo.name
    string    **参数解释：**
    节点名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].nodeInfo.status
    string    **参数解释**：
    节点状态
    **取值范围**：
    - Build：创建中，表示节点正处于创建过程中。
    - Installing：安装中，表示节点正处于纳管过程中。
    - Upgrading：升级中，表示节点正处于升级过程中。
    - Active：运行中，表示节点处于正常状态。
    - Abnormal：不可用，表示节点处于异常状态。
    - Deleting： 删除中，表示节点正处于删除过程中。
    - Error：错误，表示节点处于故障状态。
    - Repairing： 修复中，表示节点处于修复过程中。仅在节点所在节点池开启节点重启自愈策略时产生，基础自愈策略不产生此状态。
    - RepairFailed：修复失败，表示节点处于修复失败状态。仅在节点所在节点池开启节点重启自愈策略时产生，基础自愈策略不产生此状态。
    
    **默认取值**：
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].nodeInfo.nodeType
    string    **参数解释**：
    节点类型
    **取值范围**：
    - master：控制面节点
    - node：数据面节点
    **默认取值**：
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].name
    string    **参数解释：**
    检查项名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].kind
    string    **参数解释：**
    检查项类型
    **约束限制：**
    不涉及
    **取值范围：**
    - Exception：异常类，需要用户解决
    - Risk：风险类，用户确认后可选择跳过
    
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].group
    string    **参数解释：**
    检查项分组
    **约束限制：**
    不涉及
    **取值范围：**
    - LimitCheck：集群限制检查
    - MasterCheck：控制节点检查
    - NodeCheck：用户节点检查
    - AddonCheck：插件检查
    - ExecuteException：检查流程错误
    
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].level
    string    **参数解释：**
    检查项风险级别
    **约束限制：**
    不涉及
    **取值范围：**
    - Info：提示级别
    - Warning：风险级别
    - Fatal：严重级别
    
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].phase
    string    **参数解释：**
    状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：初始化
    - Running：运行中
    - Success：成功
    - Failed：失败
    
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].message
    string    **参数解释：**
    提示信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].package
    string    **参数解释：**
    组件名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].sourceFile
    string    **参数解释：**
    涉及文件路径。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].nodeMsg
    string    **参数解释：**
    节点信息。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].field
    string    **参数解释：**
    参数值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].operation
    string    **参数解释：**
    修改操作类型。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].originalValue
    string    **参数解释：**
    原始值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].value
    string    **参数解释：**
    当前值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].url
    string    **参数解释：**
    请求路径，如/apis/policy/v1beta1/podsecuritypolicies。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].userAgent
    string    **参数解释：**
    客户端信息。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.nodeRisks.[N].NodeID
    string    **参数解释：**
    用户节点ID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.addonRisks.[N].addonTemplateName
    string    **参数解释：**
    插件模板名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.addonRisks.[N].alias
    string    **参数解释：**
    插件别名。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].errorCodes.[N]
    array<string>    **参数解释：**
    错误码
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
      "kind": "PreCheckTask",
      "metadata": {
        "creationTimestamp": "2023-12-16 07:07:11.099111 +0000 UTC",
        "uid": "10b52d23-080a-4b7d-bf83-64b4687ca786",
        "updateTimestamp": "2023-12-16 07:09:10.425622 +0000 UTC"
      },
      "spec": {
        "clusterVersion": "v1.23.5-r0",
        "targetVersion": "v1.23.11-r0"
      },
      "status": {
        "addonCheckStatus": {
          "itemsStatus": [
            {
              "group": "AddonCheck",
              "kind": "Exception",
              "level": "Warning",
              "message": "addon [ CoreDNS,CCE Container Storage (Everest) ] status is abnormal, check and try again",
              "name": "AddonLimit",
              "phase": "Failed",
              "riskSource": {
                "addonRisks": [
                  {
                    "addonTemplateName": "coredns",
                    "alias": "CoreDNS"
                  },
                  {
                    "addonTemplateName": "everest",
                    "alias": "CCE Container Storage (Everest)"
                  }
                ]
              }
            },
            {
              "group": "AddonCheck",
              "kind": "Exception",
              "level": "Fatal",
              "message": "check item succeed",
              "name": "CoreDNSConfLimit",
              "phase": "Success",
              "riskSource": {}
            },
            {
              "group": "AddonCheck",
              "kind": "Risk",
              "level": "Fatal",
              "message": "check item succeed",
              "name": "EverestLimitHungVersion",
              "phase": "Success",
              "riskSource": {}
            }
          ],
          "phase": "Failed"
        },
        "clusterCheckStatus": {
          "itemsStatus": [
            {
              "group": "LimitCheck",
              "kind": "Risk",
              "level": "Info",
              "message": "check item succeed",
              "name": "DeprecatedApiCheck",
              "phase": "Success",
              "riskSource": {}
            },
            {
              "group": "LimitCheck",
              "kind": "Exception",
              "level": "Fatal",
              "message": "check item succeed",
              "name": "BlackLimit",
              "phase": "Success",
              "riskSource": {}
            },
            {
              "group": "LimitCheck",
              "kind": "Exception",
              "level": "Fatal",
              "message": "check item succeed",
              "name": "MasterSSH",
              "phase": "Success",
              "riskSource": {}
            },
            {
              "group": "LimitCheck",
              "kind": "Exception",
              "level": "Warning",
              "message": "check item succeed",
              "name": "ReleaseLimit",
              "phase": "Success",
              "riskSource": {}
            },
            {
              "group": "LimitCheck",
              "kind": "Exception",
              "level": "Warning",
              "message": "check item succeed",
              "name": "ClusterNoArm",
              "phase": "Success",
              "riskSource": {}
            }
          ],
          "phase": "Success"
        },
        "nodeCheckStatus": {
          "phase": "Success"
        },
        "phase": "Failed"
      }
    }
  ],
  "kind": "List",
  "metadata": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
