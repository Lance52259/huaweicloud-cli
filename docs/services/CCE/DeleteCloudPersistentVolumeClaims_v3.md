# DeleteCloudPersistentVolumeClaims

该API用于删除指定Namespace下的PVC（PersistentVolumeClaim）对象，并可以选择保留后端的云存储。该API待废弃，请使用Kubernetes PVC相关接口。
>存储管理的URL格式为：https://{clusterid}.Endpoint/uri。其中{clusterid}为集群ID，uri为资源路径，也即API访问的路径。如果使用https://Endpoint/uri，则必须指定请求header中的X-Cluster-ID参数。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`DELETE /api/v1/namespaces/{{namespace}}/cloudpersistentvolumeclaims/{{name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Cluster-ID
    optional    string    header    集群ID，使用**https://Endpoint/uri**这种URL格式时必须指定此参数。获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --name
    required    string    path    需要删除的PersistentVolumClaim的名称。
  --namespace
    required    string    path    指定PersistentVolumeClaim所在的命名空间。
  --deleteVolume
    optional    string    query    删除PersistentVolumeClaim后是否保留后端关联的云存储。false表示不删除，true表示删除，默认为false。
  --storageType
    optional    string    query    云存储的类型，和deleteVolume搭配使用。即deleteVolume和storageType必须同时配置。
    - bs：EVS云硬盘存储
    - nfs：SFS1.0弹性文件存储
    - obs：OBS对象存储
    - efs：SFS Turbo极速文件存储
```

## 请求示例

1. 执行 `hcloud CCE DeleteCloudPersistentVolumeClaims/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE DeleteCloudPersistentVolumeClaims/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "name": "value",
    "namespace": "value"
  },
  "query": {
    "deleteVolume": "value",
    "storageType": "value"
  }
}
```

```bash
hcloud CCE DeleteCloudPersistentVolumeClaims/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
