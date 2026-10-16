# DeleteCloudPersistentVolumes

该API用于删除指定Namespace下的PV（PersistentVolume）对象，并可以选择是否保留后端云存储。


>存储管理的URL格式为：https://{clusterid}.Endpoint/uri。其中{clusterid}为集群ID，uri为资源路径，也即API访问的路径。如果使用https://Endpoint/uri，则必须指定请求header中的X-Cluster-ID参数。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`DELETE /api/v1/cloudpersistentvolumes/{{name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Cluster-ID
    optional    string    header    集群ID，使用**https://Endpoint/uri**这种URL格式时必须指定此参数。获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --name
    required    string    path    需要删除的PersistentVolume的名称
    
    name格式为：Volume名称[?deleteVolume=BOOLEAN&storageType=云存储类型]，中括号内可省略，示例：
    
    volume-49f1?deleteVolume=true&storageType=bs
    
    volume-49f1
    
    其中：
    
    deleteVolume：删除PersistentVolume后是否保留后端关联的云存储。false表示不删除，true表示删除，默认为false。
    
    > 当为efs时，不支持删除存储，所以不能设为true。
    
    storageType：云存储的类型，和deleteVolume搭配使用。即deleteVolume和storageType必须同时配置。
    
    >   - bs：EVS云硬盘存储
    >   - nfs：SFS1.0弹性文件存储
    >   - obs：OBS对象存储
    >   - efs：SFS Turbo极速文件存储
```

## 请求示例

```bash
hcloud CCE DeleteCloudPersistentVolumes/v3 --cli-profile=profileName --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    API版本，固定值**v1**
  kind
    string    API类型，固定值**PersistentVolume**
  metadata.name
    string    PersistentVolume名称，可以包含小写字母、数字、连字符和点，开头和结尾必须是字母或数字，最长253个字符，同一namespace下name不能重复。
  metadata.labels.{*}
    string    PersistentVolume标签，key/value对格式。
    
    
    - Key：必须以字母或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符；另外可以使用DNS子域作为前缀，例如example.com/my-key，DNS子域最长253个字符。
    
    - Value：可以为空或者非空字符串，非空字符串必须以字符或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    
    
    示例："foo": "bar"
  spec.flexVolume.driver
    string    Flexvolume插件名称，请根据使用的存储类型填写：
    
    - huawei.com/fuxivol (EVS)
    - huawei.com/fuxinfs (SFS)
    - huawei.com/fuxiobs (OBS)
    - huawei.com/fuxiefs (SFS Turbo)
  spec.flexVolume.fsType
    string    文件系统类型，请根据使用的存储类型填写：
    
    - ext4： EVS云硬盘存储
    - nfs：SFS弹性文件存储
    - obs：OBS对象存储
    - efs：SFS Turbo极速文件存储
  spec.flexVolume.options.fsType
    string    文件系统类型，请根据使用的存储类型填写：
    
    - ext4 (EVS)
    - nfs (SFS)
    - obs (OBS)
    - efs (SFS Turbo)
  spec.flexVolume.options.region
    string    云存储所在的region。
  spec.flexVolume.options.volumeID
    string    云存储的UUID，如果是OBS-bucket则填入名称
  spec.flexVolume.options.storageType
    string    指定云存储的类型。
    - bs (EVS云硬盘存储)
    - nfs (SFS弹性文件存储)
    - obs (OBS对象存储)
    - efs (SFS Turbo)
  spec.persistentVolumeReclaimPolicy
    string    PersistentVolume的回收策略，包括：
    - Retain：保留策略允许手动回收资源。当 PersistentVolumeClaim被删除时，PersistentVolume仍然存在，volume 被视为“已释放”。
    
    - Recycle：回收策略会在 volume上执行基本擦除（rm -rf / thevolume / *），可被再次声明使用。
    
    - Delete：对于支持删除回收策略的卷插件，删除操作将从 Kubernetes 中删除PersistentVolume对象，并删除外部基础架构中的关联存储资产。动态配置的卷继承其 StorageClass，默认为Delete。
  spec.accessModes.[N]
    array<string>    指定volume应该具有的访问模式。
    
    - ReadWriteOnce：该卷可以被单个节点以读/写模式挂载
    
      > 集群版本为v1.13.10且storage-driver版本为1.0.19时，才支持此功能。
    
    - ReadOnlyMany：该卷可以被多个节点以只读模式挂载
    - ReadWriteMany：该卷可以被多个节点以读/写模式挂载
  status.accessModes.[N]
    array<string>    显示volume实际具有的访问模式。
  status.phase
    string    PersistentVolume当前所处的状态，包括：
    
    - Available（可用）：还是空闲资源，没有被任何PVC绑定
    - Bound（已绑定）：卷已经被PVC绑定
    - Released（已释放）：之前绑定的PVC被删除，但是资源还未被集群重新声明
    - Failed（失败）：该卷的自动回收失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "kind": "PersistentVolume",
  "metadata": {
    "creationTimestamp": "2017-05-11T08:58:51Z",
    "labels": {
      "app": "test"
    },
    "name": "pv-test",
    "resourceVersion": "180886",
    "selfLink": "/api/v1/persistentvolumes/pv-test",
    "uid": "0d93181d-3628-11e7-9093-fa163e8c373b"
  },
  "spec": {
    "accessModes": [
      "ReadWriteMany"
    ],
    "capacity": {
      "storage": "1Gi"
    },
    "flexVolume": {
      "driver": "huawei.com/fuxivol",
      "fsType": "ext4",
      "options": {
        "fsType": "ext4",
        "kubernetes.io/namespace": "default",
        "volumeID": "0781b22f-4d89-4e9c-b026-80e545cea16c"
      }
    },
    "persistentVolumeReclaimPolicy": "Delete"
  },
  "status": {
    "phase": "Available"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
