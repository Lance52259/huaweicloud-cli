# UpdateAddonInstance

更新插件实例

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/addons/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    插件实例id
  --apiVersion
    required    string    body    API版本，必须是"v3"
  --kind
    required    string    body    API类型，必须是"Addon"
  --metadata.annotations.{*}
    optional    string    body    注解
  --metadata.creationTimestamp
    optional    string    body    创建时间
  --metadata.generateName
    optional    string    body    当未提供name时，服务器使用的前缀来生成唯一名称
  --metadata.generation
    optional    string    body    资源期望状态的代数
  --metadata.labels.{*}
    optional    string    body    标签
  --metadata.managedFields.[N].apiVersion
    optional    string    body    该管理者定义字段时所依据的资源 API 版本
  --metadata.managedFields.[N].fieldsType
    optional    string    body    固定为 "FieldsV1"，标记字段结构格式
  --metadata.managedFields.[N].fieldsV1
    optional    object    body    用于存储实际被管理的字段信息
  --metadata.managedFields.[N].manager
    optional    string    body    管理者的名称
  --metadata.managedFields.[N].operation
    optional    string    body    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  --metadata.managedFields.[N].time
    optional    string    body    此管理条目被创建或最后一次更新的时间戳
  --metadata.name
    optional    string    body    资源名称
  --metadata.namespace
    optional    string    body    命名空间
  --metadata.ownerReferences.[N].apiVersion
    optional    string    body    标识引用对象的API版本
  --metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  --metadata.ownerReferences.[N].controller
    optional    boolean    body    如果为true，表示该引用指向管理该资源的控制器
  --metadata.ownerReferences.[N].kind
    optional    string    body    引用对象的类型
  --metadata.ownerReferences.[N].name
    optional    string    body    引用对象的名称
  --metadata.ownerReferences.[N].uid
    optional    string    body    引用对象的uid
  --metadata.resourceVersion
    optional    string    body    资源内部版本
  --metadata.uid
    optional    string    body    资源ID
  --metadata.updateTimestamp
    optional    string    body    更新时间
  --spec.addonTemplateLabels.[N]
    optional    array<string>    body    插件模板标签
  --spec.addonTemplateLogo
    optional    string    body    插件模板Logo
  --spec.addonTemplateName
    optional    string    body    插件模板名称
  --spec.addonTemplateType
    optional    string    body    插件模板类型
  --spec.clusterID
    optional    string    body    cluster ID信息
  --spec.description
    optional    string    body    信息说明
  --spec.namespace
    optional    string    body    命名空间
  --spec.parameters.dry_run
    optional    boolean    body    是否仅模拟安装过程
  --spec.parameters.include_hooks
    optional    boolean    body    更新或删除时是否允许hook
  --spec.parameters.name_template
    optional    string    body    发布资源的名称模板
  --spec.parameters.no_hooks
    optional    boolean    body    是否禁止hook
  --spec.parameters.recreate
    optional    boolean    body    是否强制重新创建资源
  --spec.parameters.release_version
    optional    integer    body    指定回滚版本号
  --spec.parameters.replace
    optional    boolean    body    是否允许重用已存在的名称
  --spec.parameters.reset_values
    optional    boolean    body    更新时重设values
  --spec.values.{*}
    optional    object    body    插件实例的配置参数
  --spec.version
    optional    string    body    插件版本信息
  --status.Reason
    optional    string    body    变化原因信息
  --status.currentVersion.creationTimestamp
    optional    string    body    记录创建时间
  --status.currentVersion.id
    optional    string    body    插件包版本id
  --status.currentVersion.input.{*}
    optional    object    body    输入
  --status.currentVersion.stable
    optional    boolean    body    是否为稳定版本
  --status.currentVersion.supportVersions.[N].category
    optional    string    body    支持的集群类型
  --status.currentVersion.supportVersions.[N].clusterType
    optional    string    body    支持的集群类型（BareMetal，VirtualMachine，windows等）
  --status.currentVersion.supportVersions.[N].clusterVersion.[N]
    optional    array<string>    body    支持的集群版本，支持正则表达式，如".*"匹配所有集群版本
  --status.currentVersion.translate.{*}
    optional    object    body    供界面使用的翻译信息
  --status.currentVersion.updateTimestamp
    optional    string    body    记录更新时间
  --status.currentVersion.version
    optional    string    body    插件版本信息
  --status.message
    optional    string    body    变化详细信息
  --status.status
    optional    string    body    状态信息
  --status.targetVersions.[N]
    optional    array<string>    body    目标版本信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud UCS UpdateAddonInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS UpdateAddonInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "string",
      "generateName": "string",
      "generation": "string",
      "labels": {
        "{*}": "value"
      },
      "managedFields": [
        {
          "apiVersion": "string",
          "fieldsType": "string",
          "fieldsV1": {},
          "manager": "string",
          "operation": "string",
          "time": "string"
        }
      ],
      "name": "string",
      "namespace": "string",
      "ownerReferences": [
        {
          "apiVersion": "string",
          "blockOwnerDeletion": true,
          "controller": true,
          "kind": "string",
          "name": "string",
          "uid": "string"
        }
      ],
      "resourceVersion": "string",
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "addonTemplateLabels": [
        {}
      ],
      "addonTemplateLogo": "string",
      "addonTemplateName": "string",
      "addonTemplateType": "string",
      "clusterID": "string",
      "description": "string",
      "namespace": "string",
      "parameters": {
        "dry_run": true,
        "include_hooks": true,
        "name_template": "string",
        "no_hooks": true,
        "recreate": true,
        "release_version": 0,
        "replace": true,
        "reset_values": true
      },
      "values": {
        "{*}": "value"
      },
      "version": "string"
    },
    "status": {
      "Reason": "string",
      "currentVersion": {
        "creationTimestamp": "string",
        "id": "string",
        "input": {
          "{*}": "value"
        },
        "stable": true,
        "supportVersions": [
          {
            "category": "string",
            "clusterType": "string",
            "clusterVersion": [
              {}
            ]
          }
        ],
        "translate": {
          "{*}": "value"
        },
        "updateTimestamp": "string",
        "version": "string"
      },
      "message": "string",
      "status": "string",
      "targetVersions": [
        {}
      ]
    }
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UCS UpdateAddonInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    API类型，必须是"Addon"
  apiVersion
    string    API版本，必须是"v3"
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
  spec.clusterID
    string    cluster ID信息
  spec.version
    string    插件版本信息
  spec.addonTemplateName
    string    插件模板名称
  spec.addonTemplateType
    string    插件模板类型
  spec.addonTemplateLogo
    string    插件模板Logo
  spec.addonTemplateLabels.[N]
    array<string>    插件模板标签
  spec.description
    string    信息说明
  spec.values.{*}
    object    插件实例的配置参数
  spec.parameters.dry_run
    boolean    是否仅模拟安装过程
  spec.parameters.replace
    boolean    是否允许重用已存在的名称
  spec.parameters.recreate
    boolean    是否强制重新创建资源
  spec.parameters.no_hooks
    boolean    是否禁止hook
  spec.parameters.reset_values
    boolean    更新时重设values
  spec.parameters.name_template
    string    发布资源的名称模板
  spec.parameters.release_version
    integer    指定回滚版本号
  spec.parameters.include_hooks
    boolean    更新或删除时是否允许hook
  spec.namespace
    string    命名空间
  status.status
    string    状态信息
  status.Reason
    string    变化原因信息
  status.message
    string    变化详细信息
  status.targetVersions.[N]
    array<string>    目标版本信息
  status.currentVersion.id
    string    插件包版本id
  status.currentVersion.version
    string    插件版本信息
  status.currentVersion.input.{*}
    object    输入
  status.currentVersion.stable
    boolean    是否为稳定版本
  status.currentVersion.translate.{*}
    object    供界面使用的翻译信息
  status.currentVersion.supportVersions.[N].category
    string    支持的集群类型
  status.currentVersion.supportVersions.[N].clusterType
    string    支持的集群类型（BareMetal，VirtualMachine，windows等）
  status.currentVersion.supportVersions.[N].clusterVersion.[N]
    array<string>    支持的集群版本，支持正则表达式，如".*"匹配所有集群版本
  status.currentVersion.creationTimestamp
    string    记录创建时间
  status.currentVersion.updateTimestamp
    string    记录更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "kind": "Addon",
  "metadata": {
    "creationTimestamp": "2023-07-03T10:57:43Z",
    "name": "everest",
    "uid": "******",
    "updateTimestamp": "2023-07-03T11:24:05Z"
  },
  "spec": {
    "addonTemplateLabels": [
      "Storage"
    ],
    "addonTemplateLogo": "******",
    "addonTemplateName": "everest",
    "addonTemplateType": "helm",
    "clusterID": "******",
    "description": "",
    "values": {
      "basic": {
        "bms_url": "******",
        "cluster_version": "v1.23",
        "driver_init_image_version": "2.1.30",
        "ecsEndpoint": "******",
        "everest_image_version": "2.1.30",
        "evs_url": "******",
        "iam_url": "******",
        "ims_url": "******",
        "obs_url": "******",
        "platform": "linux-amd64",
        "rbac_enabled": true,
        "sfs30_url": "******",
        "sfs_turbo_url": "******",
        "sfs_url": "******",
        "supportHcs": false,
        "swr_addr": "******",
        "swr_user": "hwofficial"
      },
      "custom": {
        "cluster_id": "******",
        "cluster_version": "v1.23.8-r0",
        "csi_attacher_detach_worker_threads": "60",
        "csi_attacher_worker_threads": "60",
        "default_vpc_id": "******",
        "disable_auto_mount_secret": false,
        "enable_node_attacher": false,
        "flow_control": {},
        "multiAZEnabled": false,
        "over_subscription": "80",
        "project_id": "******",
        "volume_attaching_flow_ctrl": "0"
      },
      "flavor": {
        "category": [
          "CCE",
          "Turbo"
        ],
        "description": "Has only one instance",
        "name": "Single",
        "replicas": 1,
        "resources": [
          {
            "limitsCpu": "250m",
            "limitsMem": "600Mi",
            "name": "everest-csi-controller",
            "requestsCpu": "250m",
            "requestsMem": "600Mi"
          },
          {
            "limitsCpu": "100m",
            "limitsMem": "300Mi",
            "name": "everest-csi-driver",
            "requestsCpu": "100m",
            "requestsMem": "300Mi"
          }
        ]
      },
      "systemAutoInject": {
        "cluster": {
          "clusterID": "******",
          "clusterNetworkMode": "vpc-router",
          "clusterVersion": "v1.23.8-r0"
        },
        "user": {
          "projectID": "******"
        }
      }
    },
    "version": "2.1.30"
  },
  "status": {
    "Reason": "addon upgrading",
    "currentVersion": {
      "creationTimestamp": "2023-05-12T16:10:05Z",
      "input": {
        "basic": {
          "bms_url": "******",
          "driver_init_image_version": "2.1.30",
          "ecsEndpoint": "******",
          "everest_image_version": "2.1.30",
          "evs_url": "******",
          "iam_url": "******",
          "ims_url": "******",
          "obs_url": "******",
          "platform": "******",
          "sfs30_url": "******",
          "sfs_turbo_url": "******",
          "sfs_url": "******",
          "supportHcs": false,
          "swr_addr": "******",
          "swr_user": "hwofficial"
        },
        "parameters": {
          "common": {
            "defaultVPCId": 1234567
          },
          "custom": {
            "cluster_id": "",
            "csi_attacher_detach_worker_threads": "60",
            "csi_attacher_worker_threads": "60",
            "default_vpc_id": "",
            "disable_auto_mount_secret": false,
            "enable_node_attacher": false,
            "flow_control": {},
            "multiAZEnabled": false,
            "over_subscription": "80",
            "project_id": "",
            "volume_attaching_flow_ctrl": "0"
          },
          "flavor1": {
            "description": "High available",
            "name": "HA",
            "replicas": 2,
            "resources": [
              {
                "limitsCpu": "250m",
                "limitsMem": "1500Mi",
                "name": "everest-csi-controller",
                "requestsCpu": "250m",
                "requestsMem": "600Mi"
              },
              {
                "limitsCpu": "500m",
                "limitsMem": "300Mi",
                "name": "everest-csi-driver",
                "requestsCpu": "100m",
                "requestsMem": "300Mi"
              }
            ]
          },
          "flavor2": {
            "description": "Has only one instance",
            "name": "Single",
            "replicas": 1,
            "resources": [
              {
                "limitsCpu": "250m",
                "limitsMem": "600Mi",
                "name": "everest-csi-controller",
                "requestsCpu": "250m",
                "requestsMem": "600Mi"
              },
              {
                "limitsCpu": "100m",
                "limitsMem": "300Mi",
                "name": "everest-csi-driver",
                "requestsCpu": "100m",
                "requestsMem": "300Mi"
              }
            ]
          },
          "flavor3": {
            "description": "custom resources",
            "name": "custom-resources",
            "replicas": 2,
            "resources": [
              {
                "limitsCpu": "250m",
                "limitsMem": "2000Mi",
                "name": "everest-csi-controller",
                "requestsCpu": "250m",
                "requestsMem": "1500Mi"
              },
              {
                "limitsCpu": "500m",
                "limitsMem": "300Mi",
                "name": "everest-csi-driver",
                "requestsCpu": "100m",
                "requestsMem": "300Mi"
              }
            ]
          }
        }
      },
      "stable": true,
      "translate": {
        "en_US": {
          "addon": {
            "changeLog": "",
            "description": ""
          },
          "description": {
            "Parameters.flavor1.description": "Deploy the add-on with two instances, delivering high availability but requiring more compute resources.",
            "Parameters.flavor1.name": "HA",
            "Parameters.flavor2.description": "Deploy the add-on with one instance.",
            "Parameters.flavor2.name": "Standalone",
            "Parameters.flavor3.name": "Custom"
          }
        },
        "fr_FR": {
          "addon": {
            "changeLog": "",
            "description": ""
          },
          "description": {
            "Parameters.flavor1.description": "Déployez avec deux instances, haute disponibilité.",
            "Parameters.flavor1.name": "HA",
            "Parameters.flavor2.description": "Déployez avec une seule instance.",
            "Parameters.flavor2.name": "Célibataire",
            "Parameters.flavor3.name": "Douane"
          }
        },
        "zh_CN": {
          "addon": {
            "changeLog": "",
            "description": ""
          },
          "description": {
            "Parameters.flavor1.description": "双实例部署，具有高可用能力，需占用更多的计算资源。",
            "Parameters.flavor1.name": "高可用",
            "Parameters.flavor2.description": "单实例部署.",
            "Parameters.flavor2.name": "单实例",
            "Parameters.flavor3.description": "自定义资源规格部署",
            "Parameters.flavor3.name": "自定义"
          }
        }
      },
      "updateTimestamp": "2023-05-12T16:10:05Z",
      "version": "2.1.30"
    },
    "message": "",
    "status": "upgrading"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
