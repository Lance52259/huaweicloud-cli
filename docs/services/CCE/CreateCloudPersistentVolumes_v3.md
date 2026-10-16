# CreateCloudPersistentVolumes

该API用于通过指定云存储服务中的云存储（如EVS、SFS、OBS）去创建PV（PersistentVolume）。


>存储管理的URL格式为：https://{clusterid}.Endpoint/uri。其中{clusterid}为集群ID，uri为资源路径，也即API访问的路径。如果使用https://Endpoint/uri，则必须指定请求header中的X-Cluster-ID参数。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v1/cloudpersistentvolumes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Cluster-ID
    optional    string    header    集群ID，使用**https://Endpoint/uri**这种URL格式时必须指定此参数。获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --apiVersion
    required    string    body    API版本，固定值**v1**
  --kind
    required    string    body    API类型，固定值**PersistentVolume**
  --metadata.name
    required    string    body    PersistentVolume名称，可以包含小写字母、数字、连字符和点，开头和结尾必须是字母或数字，最长253个字符，同一namespace下name不能重复。
  --spec.accessModes.[N]
    required    array<string>    body    指定volume应该具有的访问模式。
    
    - ReadWriteOnce：该卷可以被单个节点以读/写模式挂载
    
      > 集群版本为v1.13.10且storage-driver版本为1.0.19时，才支持此功能。
    
    - ReadOnlyMany：该卷可以被多个节点以只读模式挂载
    - ReadWriteMany：该卷可以被多个节点以读/写模式挂载
  --spec.flexVolume.driver
    required    string    body    Flexvolume插件名称，请根据使用的存储类型填写：
    
    - huawei.com/fuxivol (EVS)
    - huawei.com/fuxinfs (SFS)
    - huawei.com/fuxiobs (OBS)
    - huawei.com/fuxiefs (SFS Turbo)
  --spec.flexVolume.fsType
    required    string    body    文件系统类型，请根据使用的存储类型填写：
    
    - ext4： EVS云硬盘存储
    - nfs：SFS弹性文件存储
    - obs：OBS对象存储
    - efs：SFS Turbo极速文件存储
  --spec.flexVolume.options.fsType
    required    string    body    文件系统类型，请根据使用的存储类型填写：
    
    - ext4 (EVS)
    - nfs (SFS)
    - obs (OBS)
    - efs (SFS Turbo)
  --spec.flexVolume.options.region
    required    string    body    云存储所在的region。
  --spec.flexVolume.options.storageType
    required    string    body    指定云存储的类型。
    - bs (EVS云硬盘存储)
    - nfs (SFS弹性文件存储)
    - obs (OBS对象存储)
    - efs (SFS Turbo)
  --spec.flexVolume.options.volumeID
    required    string    body    云存储的UUID，如果是OBS-bucket则填入名称
  --metadata.labels.{*}
    optional    string    body    PersistentVolume标签，key/value对格式。
    
    
    - Key：必须以字母或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符；另外可以使用DNS子域作为前缀，例如example.com/my-key，DNS子域最长253个字符。
    
    - Value：可以为空或者非空字符串，非空字符串必须以字符或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    
    
    示例："foo": "bar"
  --spec.persistentVolumeReclaimPolicy
    optional    string    body    PersistentVolume的回收策略，包括：
    - Retain：保留策略允许手动回收资源。当 PersistentVolumeClaim被删除时，PersistentVolume仍然存在，volume 被视为“已释放”。
    
    - Recycle：回收策略会在 volume上执行基本擦除（rm -rf / thevolume / *），可被再次声明使用。
    
    - Delete：对于支持删除回收策略的卷插件，删除操作将从 Kubernetes 中删除PersistentVolume对象，并删除外部基础架构中的关联存储资产。动态配置的卷继承其 StorageClass，默认为Delete。
  --status.accessModes.[N]
    optional    array<string>    body    显示volume实际具有的访问模式。
  --status.phase
    optional    string    body    PersistentVolume当前所处的状态，包括：
    
    - Available（可用）：还是空闲资源，没有被任何PVC绑定
    - Bound（已绑定）：卷已经被PVC绑定
    - Released（已释放）：之前绑定的PVC被删除，但是资源还未被集群重新声明
    - Failed（失败）：该卷的自动回收失败
```

## 请求示例

1. 执行 `hcloud CCE CreateCloudPersistentVolumes/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreateCloudPersistentVolumes/v3 --skeleton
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
      "flexVolume": {
        "driver": "value",
        "fsType": "value",
        "options": {
          "fsType": "value",
          "region": "value",
          "storageType": "value",
          "volumeID": "value"
        }
      },
      "persistentVolumeReclaimPolicy": "value"
    },
    "status": {
      "accessModes": [
        {}
      ],
      "phase": "value"
    }
  }
}
```

```bash
hcloud CCE CreateCloudPersistentVolumes/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "apiVersion": "v1",
  "kind": "PersistentVolume",
  "metadata": {
    "creationTimestamp": "2018-01-22T03:11:03Z",
    "enable": true,
    "labels": {
      "name": "pv-test"
    },
    "name": "pv-test",
    "namespace": "default",
    "resourceVersion": "174229",
    "selfLink": "/api/v1/namespaces/default/persistentvolumes/pv-test",
    "uid": "e174188f-ff21-11e7-855b-fa163eaf5675"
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
    "phase": "Pending"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
