# ShowPoolNodeConfig

查询资源池节点自定义配置接口用于获取指定资源池节点的自定义配置信息。该接口适用于以下场景：当需要查看资源池节点的详细配置、优化资源分配或管理节点资源时，用户可通过此接口获取节点的自定义配置数据。使用该接口的前提条件是资源池节点已存在且用户具有访问该节点的权限。调用接口成功后，系统将返回资源池节点的自定义配置信息，包括硬件规格、软件环境、网络设置等详细参数。若资源池节点不存在、用户无权限访问或节点配置信息未正确配置，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/pools/{{pool_name}}/node-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  spec.configs
    object    **参数解释**： 节点自定义配置；当前支持节点绑核、是否启用缓存清理、是否启用透明大页。
    "configs": {
    			"cpu_manager": {
    				"mode": "static/none" //static为启用绑核, none为不启用绑核
    			},
    			"drop_cache": {
    				"mode": "enable/disable" // enable启用缓存清理
    			},
    			"transparent_hugepage": {
    				"mode": "always/madvise/never" // always为启用透明大页，never为关闭透明大页，madvice交给系统选择。
    			}
    }
  status.phase
    string    **参数解释**： 插件实例的状态。
    **取值范围**： 可选值如下：
    - Pending：安装中，表示插件正在安装中。
    - Running：运行中，表示插件全部实例状态都在运行中，插件正常使用。
    - Updating：升级中，表示插件正在更新中。
    - Abnormal：不可用，表示插件状态异常，插件不可使用。可单击状态查看失败原因。
    - Deleting：删除中，表示插件正在删除中。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{     \"apiVersion\": \"v2\",     \"kind\": \"NodeConfig\",     \"metadata\": {         \"name\": \"node-config\"     },     \"spec\": {         \"configs\": {             \"cpu_manager\": {                 \"mode\": \"static/none\"             },             \"drop_cache\": {                 \"mode\": \"enable/disable\"             },             \"transparent_hugepage\": {                 \"mode\": \"always/madvise/never\"             }         }     },     \"status\": {         \"phase\": \"Updating\"     } }"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
