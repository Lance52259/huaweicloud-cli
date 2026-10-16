# ListAddonInstances

获取插件实例列表

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/addons`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cluster_id
    required    string    query    集群id
  --addon_template_name
    optional    string    query    是否使用数据库存储的插件状态
  --is_database_status
    optional    string    query    插件包名字
```

## 请求示例

```bash
hcloud UCS ListAddonInstances --cli-profile=profileName --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    API类型
  apiVersion
    string    API版本
  items.[N].kind
    string    API类型，必须是"Addon"
  items.[N].apiVersion
    string    API版本，必须是"v3"
  items.[N].metadata.uid
    string    资源ID
  items.[N].metadata.name
    string    资源名称
  items.[N].metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  items.[N].metadata.namespace
    string    命名空间
  items.[N].metadata.labels.{*}
    string    标签
  items.[N].metadata.annotations.{*}
    string    注解
  items.[N].metadata.creationTimestamp
    string    创建时间
  items.[N].metadata.updateTimestamp
    string    更新时间
  items.[N].metadata.resourceVersion
    string    资源内部版本
  items.[N].metadata.generation
    string    资源期望状态的代数
  items.[N].metadata.managedFields.[N].manager
    string    管理者的名称
  items.[N].metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  items.[N].metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  items.[N].metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  items.[N].metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  items.[N].metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  items.[N].metadata.ownerReferences.[N].kind
    string    引用对象的类型
  items.[N].metadata.ownerReferences.[N].name
    string    引用对象的名称
  items.[N].metadata.ownerReferences.[N].uid
    string    引用对象的uid
  items.[N].metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  items.[N].spec.clusterID
    string    cluster ID信息
  items.[N].spec.version
    string    插件版本信息
  items.[N].spec.addonTemplateName
    string    插件模板名称
  items.[N].spec.addonTemplateType
    string    插件模板类型
  items.[N].spec.addonTemplateLogo
    string    插件模板Logo
  items.[N].spec.addonTemplateLabels.[N]
    array<string>    插件模板标签
  items.[N].spec.description
    string    信息说明
  items.[N].spec.values.{*}
    object    插件实例的配置参数
  items.[N].spec.parameters.dry_run
    boolean    是否仅模拟安装过程
  items.[N].spec.parameters.replace
    boolean    是否允许重用已存在的名称
  items.[N].spec.parameters.recreate
    boolean    是否强制重新创建资源
  items.[N].spec.parameters.no_hooks
    boolean    是否禁止hook
  items.[N].spec.parameters.reset_values
    boolean    更新时重设values
  items.[N].spec.parameters.name_template
    string    发布资源的名称模板
  items.[N].spec.parameters.release_version
    integer    指定回滚版本号
  items.[N].spec.parameters.include_hooks
    boolean    更新或删除时是否允许hook
  items.[N].spec.namespace
    string    命名空间
  items.[N].status.status
    string    状态信息
  items.[N].status.Reason
    string    变化原因信息
  items.[N].status.message
    string    变化详细信息
  items.[N].status.targetVersions.[N]
    array<string>    目标版本信息
  items.[N].status.currentVersion.id
    string    插件包版本id
  items.[N].status.currentVersion.version
    string    插件版本信息
  items.[N].status.currentVersion.input.{*}
    object    输入
  items.[N].status.currentVersion.stable
    boolean    是否为稳定版本
  items.[N].status.currentVersion.translate.{*}
    object    供界面使用的翻译信息
  items.[N].status.currentVersion.supportVersions.[N].category
    string    支持的集群类型
  items.[N].status.currentVersion.supportVersions.[N].clusterType
    string    支持的集群类型（BareMetal，VirtualMachine，windows等）
  items.[N].status.currentVersion.supportVersions.[N].clusterVersion.[N]
    array<string>    支持的集群版本，支持正则表达式，如".*"匹配所有集群版本
  items.[N].status.currentVersion.creationTimestamp
    string    记录创建时间
  items.[N].status.currentVersion.updateTimestamp
    string    记录更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "apiVersion": "v3",
      "kind": "Addon",
      "metadata": {
        "creationTimestamp": "2025-10-15T09:03:57Z",
        "name": "log-agent",
        "uid": "929633dc-2dae-4db7-84e4-a33c91370d53",
        "updateTimestamp": "2025-10-15T09:04:24Z"
      },
      "spec": {
        "addonTemplateLabels": [
          "Maintenance"
        ],
        "addonTemplateLogo": "",
        "addonTemplateName": "log-agent",
        "addonTemplateType": "helm",
        "clusterID": "871bfe78-0528-4267-8a94-d19139210f80",
        "description": "log-agent is a logging collector and forward center.",
        "namespace": "monitoring",
        "parameters": {
          "name_template": "",
          "no_hooks": false,
          "release_version": 0,
          "reset_values": false
        },
        "version": "1.7.14"
      },
      "status": {
        "Reason": "",
        "currentVersion": {
          "creationTimestamp": "2025-09-17T07:59:47Z",
          "id": "",
          "stable": true,
          "updateTimestamp": "2025-09-17T07:59:47Z",
          "version": "1.7.14"
        },
        "message": "",
        "status": "running"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
