# ShowFederationProgress

查询联邦开启进度

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/clustergroups/{{clustergroupid}}/federations/progress`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clustergroupid
    required    string    path    容器舰队id
```

## 请求示例

```bash
hcloud UCS ShowFederationProgress --cli-profile=profileName --clustergroupid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    API类型。
  apiVersion
    string    API版本，固定值“v1”，该值不可修改。
  metadata.uid
    string    资源ID
  metadata.name
    string    资源名称
  metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  metadata.namespace
    string    命名空间
  metadata.labels.{*}
    string    标签
  metadata.annotations.{*}
    string    注解
  metadata.creationTimestamp
    string    创建时间
  metadata.updateTimestamp
    string    更新时间
  metadata.resourceVersion
    string    资源内部版本
  metadata.generation
    string    资源期望状态的代数
  metadata.managedFields.[N].manager
    string    管理者的名称
  metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  metadata.ownerReferences.[N].kind
    string    引用对象的类型
  metadata.ownerReferences.[N].name
    string    引用对象的名称
  metadata.ownerReferences.[N].uid
    string    引用对象的uid
  metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  spec.type
    string    Job类型
  spec.federationUID
    string    联邦uid
  spec.resourceID
    string    资源id
  spec.resourceName
    string    资源名字
  spec.extendparam
    string    扩展参数
  status.phase
    string    Job phase
  status.reason
    string    Job reason
  status.completionTime
    string    Job完成时间
  status.startTime
    string    Job开始时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "kind": "Job",
  "metadata": {
    "creationTimestamp": "2023-07-31 13:16:20.715779 +0000 UTC",
    "uid": "70b5a14f-2fa4-11ee-bf07-0255ac1000b9",
    "updateTimestamp": "2023-07-31 13:17:24.497868 +0000 UTC"
  },
  "spec": {
    "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
    "resourceID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
    "resourceName": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
    "subJobs": [
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2023-07-31 13:16:20.740512 +0000 UTC",
          "uid": "70b66b9a-2fa4-11ee-bf07-0255ac1000b9",
          "updateTimestamp": "2023-07-31 13:16:22.100528 +0000 UTC"
        },
        "spec": {
          "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
          "type": "InstallFederationChart"
        },
        "status": {
          "completionTime": "2023-07-31 13:16:22.100528 +0000 UTC",
          "phase": "Success",
          "startTime": "2023-07-31 13:16:22.100528 +0000 UTC"
        }
      },
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2023-07-31 13:16:20.736232 +0000 UTC",
          "uid": "70b66b68-2fa4-11ee-bf07-0255ac1000b9",
          "updateTimestamp": "2023-07-31 13:17:24.490359 +0000 UTC"
        },
        "spec": {
          "extendParam": {
            "JobExtendParamKeyElbID": "69694819-67dc-44ac-ab6e-9b18087c5c4c"
          },
          "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
          "type": "CreateNetworkResource"
        },
        "status": {
          "completionTime": "2023-07-31 13:17:24.490359 +0000 UTC",
          "phase": "Success",
          "startTime": "2023-07-31 13:16:20.744891 +0000 UTC"
        }
      },
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2023-07-31 13:16:20.731295 +0000 UTC",
          "uid": "70b66afa-2fa4-11ee-bf07-0255ac1000b9",
          "updateTimestamp": "2023-07-31 13:16:22.100452 +0000 UTC"
        },
        "spec": {
          "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
          "type": "CreateCert"
        },
        "status": {
          "completionTime": "2023-07-31 13:16:22.100452 +0000 UTC",
          "phase": "Success",
          "startTime": "2023-07-31 13:16:22.100452 +0000 UTC"
        }
      },
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2023-07-31 13:16:20.726434 +0000 UTC",
          "uid": "70b66ad0-2fa4-11ee-bf07-0255ac1000b9",
          "updateTimestamp": "2023-07-31 13:16:22.093902 +0000 UTC"
        },
        "spec": {
          "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
          "type": "CreateNode"
        },
        "status": {
          "completionTime": "2023-07-31 13:16:22.093902 +0000 UTC",
          "phase": "Success",
          "startTime": "2023-07-31 13:16:20.745187 +0000 UTC"
        }
      }
    ],
    "type": "CreateFederationContainer"
  },
  "status": {
    "completionTime": "2023-07-31 13:17:24.497868 +0000 UTC",
    "phase": "Success",
    "startTime": "2023-07-31 13:16:20.721007 +0000 UTC"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
