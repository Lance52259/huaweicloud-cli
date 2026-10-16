# CreateCloudPersistentVolumeClaims

该API用于在指定的Namespace下通过云存储服务中的云存储（EVS、SFS、OBS）去创建PVC（PersistentVolumeClaim）。该API待废弃，请使用Kubernetes PVC相关接口。


>存储管理的URL格式为：https://{clusterid}.Endpoint/uri。其中{clusterid}为集群ID，uri为资源路径，也即API访问的路径。如果使用https://Endpoint/uri，则必须指定请求header中的X-Cluster-ID参数。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v1/namespaces/{{namespace}}/cloudpersistentvolumeclaims`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Cluster-ID
    optional    string    header    集群ID，使用**https://Endpoint/uri**这种URL格式时必须指定此参数。获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --namespace
    required    string    path    指定PersistentVolumeClaim所在的命名空间。
    
    使用namespace有如下约束：
    
    - 用户自定义的namespace，使用前必须先在集群中创建namespace
    
    - 系统自带的namespace：default
    
    - 不能使用kube-system与kube-public
  --apiVersion
    required    string    body    API版本，固定值**v1**
  --kind
    required    string    body    API类型，固定值**PersistentVolumeClaim**
  --metadata.name
    required    string    body    PersistentVolumeClaim名称，可以包含小写字母、数字、连字符和点，开头和结尾必须是字母或数字，最长253个字符，同一namespace下name不能重复。
  --spec.accessModes.[N]
    required    array<string>    body    指定volume应该具有的访问模式，列表中仅第一个配置参数有效。
    - ReadWriteOnce：该卷可以被单个节点以读/写模式挂载
      >集群版本为v1.13.10且storage-driver版本为1.0.19时，才支持此功能。
    - ReadOnlyMany：该卷可以被多个节点以只读模式挂载（默认）
    - ReadWriteMany：该卷可以被多个节点以读/写模式挂载
  --spec.storageType
    required    string    body    云存储的类型，和volumeID搭配使用。即volumeID和storageType必须同时被配置。
    
    - bs：EVS云存储
    - nfs：SFS1.0弹性文件存储
    - obs：OBS对象存储
    - efs：SFS Turbo极速文件存储
  --spec.volumeID
    required    string    body    资源需为已经存在的存储资源
    - 如果存储资源类型是SFS、EVS、SFS-Turbo，本参数需要填入对应资源的ID
    - 如果资源类型为OBS，本参数填入OBS名称
  --metadata.labels.{*}
    optional    string    body    PersistentVolumeClaim标签，key/value对格式。
    
    
    - Key：必须以字母或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符；另外可以使用DNS子域作为前缀，例如example.com/my-key，DNS子域最长253个字符。
    
    - Value：可以为空或者非空字符串，非空字符串必须以字符或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符。
  --spec.resources.limits.{*}
    optional    string    body    资源限制，创建时指定无效
  --spec.resources.requests.{*}
    optional    string    body    资源需求，创建时指定无效
  --spec.storageClassName
    optional    string    body    PVC的StorageClass名称
  --spec.volumeMode
    optional    string    body    PVC指定的PV类型
  --spec.volumeName
    optional    string    body    PVC绑定的PV名称
  --status.accessModes.[N]
    optional    array<string>    body    显示volume实际具有的访问模式。
  --status.capacity
    optional    string    body    底层卷的实际资源
  --status.phase
    optional    string    body    PersistentVolumeClaim当前所处的状态
```

## 请求示例

1. 执行 `hcloud CCE CreateCloudPersistentVolumeClaims/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreateCloudPersistentVolumeClaims/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "metadata": {
      "labels": {
        "{*}": "value"
      },
      "name": "value"
    },
    "spec": {
      "accessModes": [
        {}
      ],
      "resources": {
        "limits": {
          "{*}": "value"
        },
        "requests": {
          "{*}": "value"
        }
      },
      "storageClassName": "value",
      "storageType": "value",
      "volumeID": "value",
      "volumeMode": "value",
      "volumeName": "value"
    },
    "status": {
      "accessModes": [
        {}
      ],
      "capacity": "value",
      "phase": "value"
    }
  },
  "path": {
    "namespace": "value"
  }
}
```

```bash
hcloud CCE CreateCloudPersistentVolumeClaims/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  apiVersion
    string    API版本，固定值**v1**
  kind
    string    API类型，固定值**PersistentVolumeClaim**
  metadata.name
    string    PersistentVolumeClaim名称，可以包含小写字母、数字、连字符和点，开头和结尾必须是字母或数字，最长253个字符，同一namespace下name不能重复。
  metadata.labels.{*}
    string    PersistentVolumeClaim标签，key/value对格式。
    
    
    - Key：必须以字母或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符；另外可以使用DNS子域作为前缀，例如example.com/my-key，DNS子域最长253个字符。
    
    - Value：可以为空或者非空字符串，非空字符串必须以字符或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符。
  spec.volumeID
    string    资源需为已经存在的存储资源
    - 如果存储资源类型是SFS、EVS、SFS-Turbo，本参数需要填入对应资源的ID
    - 如果资源类型为OBS，本参数填入OBS名称
  spec.storageType
    string    云存储的类型，和volumeID搭配使用。即volumeID和storageType必须同时被配置。
    
    - bs：EVS云存储
    - nfs：SFS1.0弹性文件存储
    - obs：OBS对象存储
    - efs：SFS Turbo极速文件存储
  spec.accessModes.[N]
    array<string>    指定volume应该具有的访问模式，列表中仅第一个配置参数有效。
    - ReadWriteOnce：该卷可以被单个节点以读/写模式挂载
      >集群版本为v1.13.10且storage-driver版本为1.0.19时，才支持此功能。
    - ReadOnlyMany：该卷可以被多个节点以只读模式挂载（默认）
    - ReadWriteMany：该卷可以被多个节点以读/写模式挂载
  spec.storageClassName
    string    PVC的StorageClass名称
  spec.volumeName
    string    PVC绑定的PV名称
  spec.resources.limits.{*}
    string    资源限制，创建时指定无效
  spec.resources.requests.{*}
    string    资源需求，创建时指定无效
  spec.volumeMode
    string    PVC指定的PV类型
  status.accessModes.[N]
    array<string>    显示volume实际具有的访问模式。
  status.capacity
    string    底层卷的实际资源
  status.phase
    string    PersistentVolumeClaim当前所处的状态
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "apiVersion": "v1",
  "kind": "PersistentVolumeClaim",
  "metadata": {
    "creationTimestamp": "2017-04-18T02:05:42Z",
    "name": " csms-dev-create ",
    "namespace": "default",
    "resourceVersion": "1793115",
    "selfLink": "/api/v1/namespaces/default/persistentvolumeclaims/db-mysql-0",
    "uid": "86b29e16-23db-11e7-9c83-fa163ec08232"
  },
  "spec": {
    "accessModes": [
      "ReadWriteMany"
    ],
    "resources": {
      "requests": {
        "storage": "1Gi"
      }
    },
    "volumeName": "csms-dev-create "
  },
  "status": {
    "accessModes": [
      "ReadWriteMany"
    ],
    "phase": "Pending"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
