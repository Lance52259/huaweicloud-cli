# ListPoolPlugins

查询插件实例列表接口用于获取系统中已部署的插件实例信息。该接口适用于以下场景：当用户需要查看系统中已部署的插件实例、监控插件运行状态、管理插件配置或进行故障排查时，可通过此接口获取插件实例的详细信息。使用该接口的前提条件是用户具有查询权限且系统中已部署至少一个插件实例。调用该接口后，系统将返回所有插件实例的列表，包括插件名称、类型、状态、版本及部署环境等信息。若用户无权限访问或系统中未部署任何插件实例，接口将返回相应的错误信息或空列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/pools/{{pool_name}}/plugins`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**：资源池名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ListPoolPlugins --cli-profile=profileName --project_id=value --pool_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**： API版本。
    **取值范围**： 可选值如下：
    - v2
  kind
    string    **参数解释**： 资源类型。
    **取值范围**： 可选值如下：
    - PluginList：插件列表。
  items.[N].apiVersion
    string    **参数解释**： API版本。
    **取值范围**： 可选值如下：
    - v2
  items.[N].kind
    string    **参数解释**： 插件实例的类型。
    **取值范围**： 可选值如下：
    - Plugin：插件。
  items.[N].metadata.name
    string    **参数解释**： 插件实例的名称。
    **取值范围**： 不涉及。
  items.[N].metadata.creationTimestamp
    string    **参数解释**： 创建时间。
    **取值范围**： 不涉及。
  items.[N].spec.template.name
    string    **参数解释**：待安装插件模板名称，如log-agent。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  items.[N].spec.template.version
    string    **参数解释**：待安装、升级插件的版本号。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  items.[N].spec.template.inputs.{*}
    object    **参数解释**：插件模板安装参数（各插件不同），升级插件时需要填写全量安装参数，未填写参数将使用插件模板中的默认值，当前插件安装参数可通过查询插件实例接口获取。
    **约束限制**：不涉及。
  items.[N].status.phase
    string    **参数解释**： 插件实例的状态。
    **取值范围**：可选值如下：
    - Pending：安装中，表示插件正在安装中。
    - Running：运行中，表示插件全部实例状态都在运行中，插件正常使用。
    - Updating：升级中，表示插件正在更新中。
    - Abnormal：不可用，表示插件状态异常，插件不可使用。可单击状态查看失败原因。
    - Deleting：删除中，表示插件正在删除中。
  items.[N].status.version
    string    **参数解释**： 插件实例的版本。
    **取值范围**： 不涉及。
  items.[N].status.reason
    string    **参数解释**： 插件实例安装失败的详细信息。
    **取值范围**： 不涉及。
  items.[N].status.values
    string    **参数解释**： 插件实例的安装参数（各插件不同）。
    **取值范围**： 不涉及。
  items.[N].status.resources.[N].involvedObject.kind
    string    **参数解释**： 资源对象的API类型，例如，DaemonSet、Deployment 等。
    **取值范围**： 不涉及。
  items.[N].status.resources.[N].involvedObject.apiVersion
    string    **参数解释**： 资源对象的API版本。
    **取值范围**： 不涉及。
  items.[N].status.resources.[N].involvedObject.namespace
    string    **参数解释**： 资源对象的命名空间。
    **取值范围**： 不涉及。
  items.[N].status.resources.[N].involvedObject.name
    string    **参数解释**： 资源对象的名称。
    **取值范围**： 不涉及。
  items.[N].status.resources.[N].involvedObject.uid
    string    **参数解释**： 资源对象的唯一标识符（UID）。
    **取值范围**： 不涉及。
  items.[N].status.resources.[N].involvedObject.resourceVersion
    string    **参数解释**： 资源对象的当前版本。
    **取值范围**： 不涉及。
  items.[N].status.resources.[N].replicas
    integer    **参数解释**： 资源对象的副本数。
    **取值范围**： 不涉及。
  items.[N].status.resources.[N].limits.{*}
    string    **参数解释**： 申请的资源限制。
  items.[N].status.resources.[N].requests.{*}
    string    **参数解释**： 申请的资源需求。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v2",
  "items": [
    {
      "apiVersion": "v2",
      "kind": "Plugin",
      "metadata": {
        "creationtimestamp": "2025-01-22T03:01:53Z",
        "name": "lite-cluster-ac7339d4-4858-11ec-9d-0200b0b-gpu-beta"
      },
      "spec": {
        "template": {
          "name": "gpu-beta"
        }
      },
      "status": {
        "phase": "Running",
        "reason": "Upgrade complete",
        "version": "1.2.15"
      }
    },
    {
      "apiVersion": "v2",
      "kind": "Plugin",
      "metadata": {
        "creationtimestamp": "2025-01-22T03:01:53Z",
        "name": "lite-cluster-ac7339d4-4858-11ec-a79d-0255ac100b0b-os-node-agent"
      },
      "spec": {
        "template": {
          "inputs": {
            "configs": {
              "metric_config": {
                "backNodeUp": true,
                "enable": true,
                "exporter": {
                  "enable": false,
                  "port": "10120"
                },
                "namespaces": [
                  "monitoring"
                ],
                "prometheus": {
                  "accessCode": "",
                  "prometheusId": ""
                },
                "uplink": "both"
              }
            }
          },
          "name": "os-node-agent",
          "version": "6.8.0-20250219120620"
        }
      },
      "status": {
        "phase": "Running",
        "reason": "Upgrade complete",
        "version": "6.8.0-20250219120620"
      }
    }
  ],
  "kind": "PluginList"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
