# ListPolicyDefinitions

获取策略定义列表

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/policydefinitions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud UCS ListPolicyDefinitions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].kind
    string    API类型，固定值“ConstraintTemplate”
  items.[N].apiVersion
    string    API版本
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
  items.[N].spec
    object    约束模板的详细属性
  kind
    string    API类型
  apiVersion
    string    API版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "apiVersion": "templates.gatekeeper.sh/v1beta1",
      "kind": "ConstraintTemplate",
      "metadata": {
        "annotations": {
          "description-chinese": "限制Pod使用指定的Volume挂载类型",
          "name-chinese": "K8sPSPVolumeTypes",
          "tag-chinese": "容器/应用安全策略"
        },
        "creationTimestamp": "2023-02-16 12:53:43.050938 +0000 UTC",
        "name": "k8spspvolumetypes",
        "uid": "f1519ae2-adf8-11ed-9f9c-0255ac100186",
        "updateTimestamp": "2025-11-05 03:29:41.797896 +0000 UTC"
      },
      "spec": {
        "constraintTemplate": {
          "apiVersion": "templates.gatekeeper.sh/v1",
          "kind": "ConstraintTemplate",
          "metadata": {
            "annotations": {
              "description": "Restricts mountable volume types to those specified by the user. Corresponds to the `volumes` field in a PodSecurityPolicy.",
              "description-chinese": "限制Pod使用指定的Volume挂载类型",
              "level": "3",
              "metadata.gatekeeper.sh/title": "Volume Types",
              "metadata.gatekeeper.sh/version": "1.0.0",
              "name-chinese": "K8sPSPVolumeTypes",
              "tag": "Container/ApplicationSecurityPolicies",
              "tag-chinese": "容器/应用安全策略",
              "targetKind": "Pod",
              "type": "security"
            },
            "name": "k8spspvolumetypes"
          }
        },
        "description": "Restricts mountable volume types to those specified by the user. Corresponds to the `volumes` field in a PodSecurityPolicy.",
        "level": "3",
        "official": true,
        "officialTag": "Container/ApplicationSecurityPolicies",
        "tag": "k1",
        "targetKind": "Pod",
        "type": "security"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
