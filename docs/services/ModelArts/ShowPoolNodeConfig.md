# ShowPoolNodeConfig

查询资源池节点自定义配置接口用于获取指定资源池节点的自定义配置信息。该接口适用于以下场景：当需要查看资源池节点的详细配置、优化资源分配或管理节点资源时，用户可通过此接口获取节点的自定义配置数据。使用该接口的前提条件是资源池节点已存在且用户具有访问该节点的权限。调用接口成功后，系统将返回资源池节点的自定义配置信息，包括硬件规格、软件环境、网络设置等详细参数。若资源池节点不存在、用户无权限访问或节点配置信息未正确配置，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/pools/{{pool_name}}/node-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**：池名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowPoolNodeConfig --cli-profile=profileName --project_id=value --pool_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**： 固定为v2。
    **取值范围**： 不涉及。
  kind
    string    **参数解释**： 固定为NodeConfig。
    **取值范围**： 不涉及。
  metadata.name
    string    **参数解释**： 固定为node-config。
    **取值范围**： 不涉及。
  spec.configs.image_warm_up.[N].id
    string    **参数解释**：镜像预热任务ID。
    **约束限制**：系统自动生成。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  spec.configs.image_warm_up.[N].name
    string    **参数解释**：镜像预热任务名称。
    **约束限制**：由4~32位小写字母、数字或"-"组成。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  spec.configs.image_warm_up.[N].creationTimestamp
    string    **参数解释**：镜像预热任务的创建时间。
    **约束限制**：系统自动填充。
    **取值范围**：RFC3339格式时间。
    **默认取值**：不涉及。
  spec.configs.image_warm_up.[N].type
    string    **参数解释**：镜像类型。
    **约束限制**：不涉及。
    **取值范围**：SWR。
    **默认取值**：不涉及。
  spec.configs.image_warm_up.[N].image
    string    **参数解释**：需要预热的镜像地址。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  spec.configs.cpu_manager.mode
    string    **参数解释**：CPU管理策略模式。
    **约束限制**：不涉及。
    **取值范围**：static、none。
    **默认取值**：不涉及。
  spec.configs.drop_cache.mode
    string    **参数解释**：缓存清理开关。
    **约束限制**：不涉及。
    **取值范围**：enable、disable。
    **默认取值**：不涉及。
  spec.configs.transparent_hugepage.mode
    string    **参数解释**：透明大页模式。
    **约束限制**：不涉及。
    **取值范围**：always、madvise、never。
    **默认取值**：不涉及。
  status.phase
    string    **参数解释**： 节点配置的执行状态。
    **约束限制**：不涉及。
    **取值范围**： 可选值如下：
    - Pending：安装中，表示插件正在安装中。
    - Running：运行中，表示插件全部实例状态都在运行中，插件正常使用。
    - Updating：升级中，表示插件正在更新中。
    - Abnormal：不可用，表示插件状态异常，插件不可使用。可单击状态查看失败原因。
    - Deleting：删除中，表示插件正在删除中。
    **默认取值**：不涉及。
  status.configsStatus.image_warm_up.state
    string    **参数解释**：镜像预热任务的整体状态。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - Success：全部成功，所有镜像在所有节点上均预热成功。
    - Failed：全部失败，所有镜像在所有节点上均预热失败。
    - Pulling：预热中，镜像正在被拉取。
    - PartialCompletion：部分完成，部分镜像成功、部分失败或部分节点成功。
    - Unknown：未知状态，解析节点上报数据异常。
    **默认取值**：不涉及。
  status.configsStatus.image_warm_up.message
    string    **参数解释**：镜像预热任务的详细结果信息（JSON格式字符串），包含以下字段：
    - successfulImages：预热成功的镜像列表
    - failedImages：预热失败的镜像列表
    - partialSuccess：部分节点成功的镜像列表
    - pendingImages：尚未完成预热的镜像列表
    - additionalInfos：失败原因等附加信息（如镜像不存在、拉取超时、拉取失败、镜像仓库中manifest不存在）
    - successfulImagesConfig：成功镜像的配置详情（id、name、creationTimestamp、type、image）
    - failedImagesConfig：失败镜像的配置详情
    - partialSuccessConfig：部分成功镜像的配置详情
    - pendingImagesConfig：待预热镜像的配置详情
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{     \"apiVersion\": \"v2\",     \"kind\": \"NodeConfig\",     \"metadata\": {         \"name\": \"node-config\"     },     \"spec\": {         \"configs\": {             \"cpu_manager\": {                 \"mode\": \"static/none\"             },             \"drop_cache\": {                 \"mode\": \"enable/disable\"             },             \"transparent_hugepage\": {                 \"mode\": \"always/madvise/never\"             }         }     },     \"status\": {         \"phase\": \"Updating\"     } }"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
