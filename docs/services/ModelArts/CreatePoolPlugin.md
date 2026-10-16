# CreatePoolPlugin

创建插件实例接口用于在系统中创建一个新的插件实例。该接口适用于以下场景：当需要扩展系统功能、部署新的插件、更新现有插件配置或测试插件时，用户可通过此接口创建指定插件的实例。使用该接口的前提条件是插件已存在且用户具有管理员权限或插件管理权限。创建操作完成后，插件实例将被成功创建并处于可用状态，相关配置信息将被记录。若插件不存在、用户无权限操作、配置参数错误或系统资源不足，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/pools/{{pool_name}}/plugins`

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
  --apiVersion
    required    string    body    **参数解释**：API资源类型，固定值“Plugin”，该值不可修改。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --kind
    required    string    body    **参数解释**：API版本，固定值“v2”，该值不可修改。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.template.name
    required    string    body    **参数解释**：待安装插件模板名称，如log-agent。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.template.inputs.{*}
    optional    object    body    **参数解释**：插件模板安装参数（各插件不同），升级插件时需要填写全量安装参数，未填写参数将使用插件模板中的默认值，当前插件安装参数可通过查询插件实例接口获取。
    **约束限制**：不涉及。
  --spec.template.version
    optional    string    body    **参数解释**：待安装、升级插件的版本号。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts CreatePoolPlugin --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreatePoolPlugin --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "spec": {
      "template": {
        "inputs": {
          "{*}": "value"
        },
        "name": "value",
        "version": "value"
      }
    }
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts CreatePoolPlugin --cli-profile=profileName --cli-jsonInput=request.json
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
    string    **参数解释**： 插件实例的类型。
    **取值范围**： 可选值如下：
    - Plugin：插件。
  metadata.name
    string    **参数解释**： 插件实例的名称。
    **取值范围**： 不涉及。
  metadata.creationTimestamp
    string    **参数解释**： 创建时间。
    **取值范围**： 不涉及。
  spec.template.name
    string    **参数解释**：待安装插件模板名称，如log-agent。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  spec.template.version
    string    **参数解释**：待安装、升级插件的版本号。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  spec.template.inputs.{*}
    object    **参数解释**：插件模板安装参数（各插件不同），升级插件时需要填写全量安装参数，未填写参数将使用插件模板中的默认值，当前插件安装参数可通过查询插件实例接口获取。
    **约束限制**：不涉及。
  status.phase
    string    **参数解释**： 插件实例的状态。
    **取值范围**：可选值如下：
    - Pending：安装中，表示插件正在安装中。
    - Running：运行中，表示插件全部实例状态都在运行中，插件正常使用。
    - Updating：升级中，表示插件正在更新中。
    - Abnormal：不可用，表示插件状态异常，插件不可使用。可单击状态查看失败原因。
    - Deleting：删除中，表示插件正在删除中。
  status.version
    string    **参数解释**： 插件实例的版本。
    **取值范围**： 不涉及。
  status.reason
    string    **参数解释**： 插件实例安装失败的详细信息。
    **取值范围**： 不涉及。
  status.values
    string    **参数解释**： 插件实例的安装参数（各插件不同）。
    **取值范围**： 不涉及。
  status.resources.[N].involvedObject.kind
    string    **参数解释**： 资源对象的API类型，例如，DaemonSet、Deployment 等。
    **取值范围**： 不涉及。
  status.resources.[N].involvedObject.apiVersion
    string    **参数解释**： 资源对象的API版本。
    **取值范围**： 不涉及。
  status.resources.[N].involvedObject.namespace
    string    **参数解释**： 资源对象的命名空间。
    **取值范围**： 不涉及。
  status.resources.[N].involvedObject.name
    string    **参数解释**： 资源对象的名称。
    **取值范围**： 不涉及。
  status.resources.[N].involvedObject.uid
    string    **参数解释**： 资源对象的唯一标识符（UID）。
    **取值范围**： 不涉及。
  status.resources.[N].involvedObject.resourceVersion
    string    **参数解释**： 资源对象的当前版本。
    **取值范围**： 不涉及。
  status.resources.[N].replicas
    integer    **参数解释**： 资源对象的副本数。
    **取值范围**： 不涉及。
  status.resources.[N].limits.{*}
    string    **参数解释**： 申请的资源限制。
  status.resources.[N].requests.{*}
    string    **参数解释**： 申请的资源需求。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v2",
  "kind": "Plugin",
  "spec": {
    "template": {
      "inputs": {
        "custom": {
          "enable_dnsconfig_admission": true,
          "nameserver": "135.0.0.1",
          "ndots": "8",
          "search": "1321"
        },
        "flavor": {
          "description": "High available",
          "name": "HA",
          "resources": [
            {
              "limitsCpu": "250m",
              "limitsMem": "512Mi",
              "name": "node-local-dns-admission-controller",
              "replicas": 2,
              "requestsCpu": "250m",
              "requestsMem": "512Mi"
            },
            {
              "limitsCpu": "500m",
              "limitsMem": "512Mi",
              "name": "node-local-dns-cache",
              "requestsCpu": "25m",
              "requestsMem": "5Mi"
            }
          ],
          "size": "large"
        }
      },
      "name": "node-local-dns",
      "version": "1.6.36"
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
