# ShowAutopilotClusterUpgradeInfo

获取集群升级相关信息

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/upgradeinfo`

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
hcloud CCE ShowAutopilotClusterUpgradeInfo/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释：**
    类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  apiVersion
    string    **参数解释：**
    API版本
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
  spec.lastUpgradeInfo.phase
    string    **参数解释：**
    升级任务状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：初始化
    - Running：运行中
    - Pause：暂停
    - Success：成功
    - Failed：失败
    
    **默认取值：**
    不涉及
  spec.lastUpgradeInfo.progress
    string    **参数解释：**
    升级任务进度
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.lastUpgradeInfo.completionTime
    string    **参数解释：**
    升级任务结束时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.versionInfo.release
    string    **参数解释：**
    正式版本号，如：v1.19.10
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.versionInfo.patch
    string    **参数解释：**
    补丁版本号，如r0
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.versionInfo.suggestPatch
    string    **参数解释：**
    推荐升级的目标补丁版本号，如r0
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.versionInfo.targetVersions.[N]
    array<string>    **参数解释：**
    目标版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.upgradeFeatureGates.supportUpgradePageV4
    boolean    **参数解释：**
    集群升级Console界面是否支持V4版本，该字段一般由CCE Console使用。
    **约束限制：**
    不涉及
    **取值范围：**
    - true：支持V4版本
    - false：不支持V4版本
    
    **默认取值：**
    不涉及
  status.phase
    string    **参数解释：**
    升级任务状态
    **约束限制：**
    不涉及
    **取值范围：**
    - Init：初始化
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
  "kind": "UpgradeInfo",
  "metadata": {},
  "spec": {
    "lastUpgradeInfo": {
      "completionTime": "2023-11-25 11:18:54.478926 +0800 CST",
      "phase": "Success"
    },
    "upgradeFeatureGates": {
      "supportUpgradePageV4": true
    },
    "versionInfo": {
      "patch": "r0",
      "release": "v1.27.2",
      "suggestPatch": "r0",
      "targetVersions": [
        "v1.27.3-r0"
      ]
    }
  },
  "status": {
    "completionTime": "2023-11-25 11:18:54.478926 +0800 CST",
    "phase": "Success"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
