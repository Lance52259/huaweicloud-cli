# PatchNodeConfig

更新资源池节点自定义配置接口用于修改资源池节点的个性化设置。该接口适用于以下场景：当资源池节点需要调整资源分配策略、更新性能参数、创建/删除镜像预热任务或变更其他自定义配置时，用户可通过此接口更新指定资源池节点的自定义配置信息。使用该接口的前提条件是资源池节点已存在且用户具有管理员权限。更新操作完成后，资源池节点的自定义配置将被更新并生效，相关变更将被记录以便后续查询。若资源池节点不存在、用户无权限操作或配置参数格式不正确，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PATCH /v2/{{project_id}}/pools/{{pool_name}}/node-config`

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
  --spec.configs.cpu_manager.mode
    optional    string    body    **参数解释**：CPU管理策略模式。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - static：静态绑核。
    - none：不绑定。
    **默认取值**：不涉及。
  --spec.configs.drop_cache.mode
    optional    string    body    **参数解释**：缓存清理开关。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - enable：启用。
    - disable：禁用。
    **默认取值**：不涉及。
  --spec.configs.image_warm_up.[N].creationTimestamp
    optional    string    body    **参数解释**：镜像预热任务的创建时间。
    **约束限制**：选填。新增任务时无需填写，系统自动填充为当前时间。
    **取值范围**：RFC3339格式时间，例如2026-08-14T19:53:27+08:00。
    **默认取值**：不涉及。
  --spec.configs.image_warm_up.[N].id
    optional    string    body    **参数解释**：镜像预热任务ID。
    **约束限制**：选填。新增任务时无需填写，系统自动生成；格式为image-warm-up-task-<uuid>。删除已有任务时必须填写，通过id标识区分。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.configs.image_warm_up.[N].image
    optional    string    body    **参数解释**：需要预热的镜像地址，例如swr.xxx.com/namespace/repository:v1.0。
    **约束限制**：必填。同一请求内镜像地址不可重复。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.configs.image_warm_up.[N].name
    optional    string    body    **参数解释**：镜像预热任务名称。
    **约束限制**：必填。由4~32位小写字母、数字或"-"组成，以字母开头、以字母或数字结尾；同一请求内任务名称不可重复。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.configs.image_warm_up.[N].type
    optional    string    body    **参数解释**：镜像类型。
    **约束限制**：必填。指定镜像的来源类型。
    **取值范围**：可选值如下：
    - SWR：华为云容器镜像服务。
    **默认取值**：不涉及。
  --spec.configs.transparent_hugepage.mode
    optional    string    body    **参数解释**：透明大页模式。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - always：始终启用。
    - madvise：建议启用。
    - never：不启用。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts PatchNodeConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts PatchNodeConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "spec": {
      "configs": {
        "cpu_manager": {
          "mode": "none"
        },
        "drop_cache": {
          "mode": "disable"
        },
        "image_warm_up": [
          {
            "creationTimestamp": "2026-08-14T19:53:27+08:00",
            "id": "image-warm-up-task-xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
            "image": "swr.xxx.com/namespace/repository:v1.0",
            "name": "warmup-task-1",
            "type": "SWR"
          }
        ],
        "transparent_hugepage": {
          "mode": "never"
        }
      }
    }
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts PatchNodeConfig --cli-profile=profileName --cli-jsonInput=request.json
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
