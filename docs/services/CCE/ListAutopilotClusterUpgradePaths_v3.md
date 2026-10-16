# ListAutopilotClusterUpgradePaths

获取集群升级路径

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v3/clusterupgradepaths`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCE ListAutopilotClusterUpgradePaths/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释：**
    API版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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
  upgradePaths.[N].version
    string    **参数解释：**
    集群版本，v1.19及以下集群形如v1.19.16-r20，v1.21及以上形如v1.21,v1.23，详细请参考CCE集群版本号说明。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  upgradePaths.[N].platformVersion
    string    **参数解释：**
    CCE集群平台版本号，表示集群版本(version)下的内部版本。用于跟踪某一集群版本内的迭代，集群版本内唯一，跨集群版本重新计数。
    platformVersion格式为：cce.X.Y
    - X: 表示内部特性版本。集群版本中特性或者补丁修复，或者OS支持等变更场景。其值从1开始单调递增。
    - Y: 表示内部特性版本的补丁版本。仅用于特性版本上线后的软件包更新，不涉及其他修改。其值从0开始单调递增。
    
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  upgradePaths.[N].targetVersions.[N]
    array<string>    **参数解释：**
    可升级的目标版本，如v1.25.1-r0，关于版本号格式请参考CCE集群版本号说明。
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
  "kind": "ClusterUpgradePaths",
  "metadata": {},
  "upgradePaths": [
    {
      "platformVersion": "cce.5.0",
      "targetVersions": [
        "v1.25.6-r0",
        "v1.27.3-r0"
      ],
      "version": "v1.25"
    },
    {
      "platformVersion": "cce.4.0",
      "targetVersions": [
        "v1.25.6-r0",
        "v1.27.3-r0"
      ],
      "version": "v1.25"
    },
    {
      "platformVersion": "cce.10.0",
      "targetVersions": [
        "v1.23.11-r0",
        "v1.25.6-r0",
        "v1.27.3-r0"
      ],
      "version": "v1.23"
    },
    {
      "platformVersion": "cce.9.0",
      "targetVersions": [
        "v1.23.11-r0",
        "v1.25.6-r0",
        "v1.27.3-r0"
      ],
      "version": "v1.23"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
