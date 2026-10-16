# RollbackAddonInstance

将插件实例回滚到升级前的版本。只有在当前插件实例版本支持回滚到升级前的版本（status.isRollbackable为true），且插件实例状态为running（运行中）、available（可用）、abnormal（不可用）、upgradeFailed（升级失败）、rollbackFailed（回滚失败）时支持回滚。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/addons/{{id}}/operation/rollback`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    **参数解释**：
    插件实例ID。
    **约束限制**：
    不涉及
    **取值范围**：
    UUID格式，长度范围1~255位。
    **默认取值**：
    不涉及
  --clusterID
    required    string    body    **参数解释**：
    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CCE RollbackAddonInstance/v3 --cli-profile=profileName --id=value --clusterID=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释**：
    API类型，固定值"Addon"，该值不可修改。
    **约束限制**：
    该值不可修改
    **取值范围**：
    - Addon
    
    **默认取值**：
    Addon
  apiVersion
    string    **参数解释**：
    API版本，固定值"v3"，该值不可修改。
    **约束限制**：
    该值不可修改
    **取值范围**：
    - v3
    
    **默认取值**：
    v3
  metadata.uid
    string    **参数解释**：
    插件实例唯一ID标识，创建成功后系统自动生成。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.name
    string    **参数解释**：
    插件名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.alias
    string    **参数解释**：
    插件别名。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.labels.{*}
    string    **参数解释**：
    插件标签，key/value对格式，接口保留字段，填写不会生效。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.annotations.{*}
    string    **参数解释**：
    插件注解，由key/value组成。
    **约束限制**：
    不涉及
    **取值范围**：
    - 安装时固定值为{"addon.install/type":"install"}
    - 升级时固定值为{"addon.upgrade/type":"upgrade"}
    
    **默认取值**：
    不涉及
  metadata.updateTimestamp
    string    **参数解释**：
    更新时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.creationTimestamp
    string    **参数解释**：
    创建时间，创建成功后系统自动生成，填写无效。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.clusterID
    string    **参数解释**：
    集群ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.version
    string    **参数解释**：
    插件模板版本号，如1.0.0。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.addonTemplateName
    string    **参数解释**：
    插件模板名称，如coredns。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.addonTemplateType
    string    **参数解释**：
    插件模板类型。
    **约束限制**：
    不涉及
    **取值范围**：
    - helm：表示使用Helm包进行部署的模板类型
    - static：表示静态模板类型
    
    **默认取值**：
    不涉及
  spec.addonTemplateLogo
    string    **参数解释**：
    插件模板logo图片的地址。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.addonTemplateLabels.[N]
    array<string>    **参数解释**：
    插件模板所属类型。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.description
    string    **参数解释**：
    插件模板描述。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.values.{*}
    object    **参数解释**：
    插件模板安装参数（各插件不同），请根据具体插件模板信息填写安装参数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.status
    string    **参数解释**：
    插件实例状态。
    **约束限制**：
    不涉及
    **取值范围**：
    - running：运行中，表示插件全部实例状态都在运行中，插件正常使用。
    - abnormal：不可用，表示插件状态异常，插件不可使用。可单击插件名称查看实例异常事件。
    - installing：安装中，表示插件正在安装中。
    - installFailed：安装失败，表示插件安装失败，需要卸载后重新安装。
    - upgrading：升级中，表示插件正在更新中。
    - upgradeFailed：升级失败，表示插件升级失败，可重试升级或卸载后重新安装。
    - deleting：删除中，表示插件正在删除中。
    - deleteFailed：删除失败，表示插件删除失败，可重试卸载。
    - deleteSuccess：删除成功，表示插件删除成功。
    - available：部分就绪，表示插件下只有部分实例状态为运行中，插件部分功能可用。
    - rollbacking：回滚中，表示插件正在回滚中。
    - rollbackFailed：回滚失败，表示插件回滚失败，可重试回滚或卸载后重新安装。
    - unknown：未知状态，表示插件模板实例不存在。
    
    **默认取值**：
    不涉及
  status.Reason
    string    **参数解释**：
    插件安装失败原因。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.message
    string    **参数解释**：
    安装错误详情。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.targetVersions.[N]
    array<string>    **参数解释**：
    此插件版本，支持升级的集群版本。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.currentVersion.version
    string    **参数解释**：
    插件版本号。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.currentVersion.input
    object    **参数解释**：
    插件安装参数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.currentVersion.stable
    boolean    **参数解释**：
    是否为稳定版本。
    **约束限制**：
    不涉及
    **取值范围**：
    - true：稳定版本
    - false：非稳定版本
    
    **默认取值**：
    不涉及
  status.currentVersion.translate
    object    **参数解释**：
    供界面使用的翻译信息。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.currentVersion.supportVersions.[N].clusterType
    string    **参数解释**：
    支持的集群类型。
    **约束限制**：
    CCE Autopilot集群仅支持VirtualMachine类型
    **取值范围**：
    - VirtualMachine：CCE集群，控制节点架构为X86
    - BareMetal：裸金属集群，控制节点部署在裸金属服务器上
    - ARM64：鲲鹏集群，控制节点架构为鲲鹏
    
    **默认取值**：
    不涉及
  status.currentVersion.supportVersions.[N].clusterVersion.[N]
    array<string>    **参数解释**：
    支持的集群版本（正则表达式）。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.currentVersion.supportVersions.[N].category.[N]
    array<string>    **参数解释**：
    作用的集群类型。
    **约束限制**：
    不涉及
    **取值范围**：
    - CCE：CCE Standard集群
    - Turbo：CCE Turbo集群
    - Autopilot：CCE Autopilot集群
    
    **默认取值**：
    为空时默认为CCE Standard，CCE Turbo集群
  status.currentVersion.creationTimestamp
    string    **参数解释**：
    创建时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.currentVersion.updateTimestamp
    string    **参数解释**：
    更新时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.isRollbackable
    boolean    **参数解释**：
    是否支持回滚到插件升级前的插件版本。
    **约束限制**：
    不涉及
    **取值范围**：
    - true：支持回滚
    - false：不支持回滚
    
    **默认取值**：
    不涉及
  status.previousVersion
    string    **参数解释**：
    插件升级或回滚前的版本。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "kind": "Addon",
  "metadata": {
    "alias": "everest",
    "creationTimestamp": "2023-03-15T02:48:01Z",
    "name": "everest",
    "uid": "******",
    "updateTimestamp": "2023-03-15T04:18:45Z"
  },
  "spec": {
    "addonTemplateLabels": [
      "Storage"
    ],
    "addonTemplateLogo": "******",
    "addonTemplateName": "everest",
    "addonTemplateType": "helm",
    "clusterID": "******",
    "description": "Everest is a cloud native container storage system based on CSI, used to support cloud storages services for Kubernetes",
    "values": {
      "basic": {
        "base_image": "euleros",
        "bms_url": "******",
        "cluster_version": "v1.25",
        "driver_init_image_version": "2.1.16",
        "ecsEndpoint": "******",
        "euleros_version": "2.2.5",
        "everest_image_version": "2.1.16",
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
        "swr_user": "******"
      },
      "custom": {
        "cluster_id": "******",
        "cluster_version": "v1.25.3-r0",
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
      "multiAZPreferred": {
        "podAntiAffinity": {
          "preferredDuringSchedulingIgnoredDuringExecution": [
            {
              "podAffinityTerm": {
                "labelSelector": {
                  "matchExpressions": [
                    {
                      "key": "app",
                      "operator": "In",
                      "values": [
                        "everest-csi-controller"
                      ]
                    }
                  ]
                },
                "topologyKey": "topology.kubernetes.io/zone"
              },
              "weight": 100
            }
          ]
        }
      },
      "multiAZRequired": {
        "podAntiAffinity": {
          "requiredDuringSchedulingIgnoredDuringExecution": [
            {
              "labelSelector": {
                "matchExpressions": [
                  {
                    "key": "app",
                    "operator": "In",
                    "values": [
                      "everest-csi-controller"
                    ]
                  }
                ]
              },
              "topologyKey": "topology.kubernetes.io/zone"
            }
          ]
        }
      },
      "systemAutoInject": {
        "cluster": {
          "category": "CCE",
          "clusterID": "******",
          "clusterNetworkMode": "vpc-router",
          "clusterVersion": "v1.25.3-r0"
        },
        "user": {
          "projectID": "******"
        }
      },
      "tolerations": [
        {
          "effect": "NoExecute",
          "key": "node.kubernetes.io/not-ready",
          "operator": "Exists",
          "tolerationSeconds": 60
        },
        {
          "effect": "NoExecute",
          "key": "node.kubernetes.io/unreachable",
          "operator": "Exists",
          "tolerationSeconds": 60
        }
      ]
    },
    "version": "2.1.16"
  },
  "status": {
    "Reason": "Rollback to 4",
    "currentVersion": {
      "creationTimestamp": "2023-02-21T16:29:02Z",
      "input": {
        "basic": {
          "bms_url": "******",
          "driver_init_image_version": "2.1.16",
          "ecsEndpoint": "******",
          "everest_image_version": "2.1.16",
          "evs_url": "******",
          "iam_url": "******",
          "ims_url": "******",
          "obs_url": "******",
          "platform": "linux-amd64",
          "sfs30_url": "******",
          "sfs_turbo_url": "******",
          "sfs_url": "******",
          "supportHcs": false,
          "swr_addr": "******",
          "swr_user": "******"
        },
        "parameters": {
          "common": {
            "defaultVPCId": 0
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
      "supportVersions": [
        {
          "category": [
            "CCE",
            "Turbo",
            "Autopilot"
          ],
          "clusterType": "VirtualMachine",
          "clusterVersion": [
            "v1.(30|31|32|33|34|35|36).*"
          ]
        },
        {
          "category": [
            "CCE",
            "Turbo",
            "Autopilot"
          ],
          "clusterType": "ARM64",
          "clusterVersion": [
            "v1.(30|31|32|33|34|35|36).*"
          ]
        }
      ],
      "translate": {
        "en_US": {
          "addon": {
            "changeLog": "******",
            "description": "******"
          },
          "description": {
            "Parameters.flavor1.description": "******",
            "Parameters.flavor1.name": "******",
            "Parameters.flavor2.description": "******",
            "Parameters.flavor2.name": "******",
            "Parameters.flavor3.name": "******"
          }
        },
        "zh_CN": {
          "addon": {
            "changeLog": "******",
            "description": "******"
          },
          "description": {
            "Parameters.flavor1.description": "******",
            "Parameters.flavor1.name": "******",
            "Parameters.flavor2.description": "******",
            "Parameters.flavor2.name": "******",
            "Parameters.flavor3.description": "******",
            "Parameters.flavor3.name": "******"
          }
        }
      },
      "updateTimestamp": "2023-02-22T06:49:50Z",
      "version": "2.1.16"
    },
    "isRollbackable": false,
    "message": "",
    "previousVersion": "2.1.19",
    "status": "rollbacking",
    "targetVersions": [
      "2.1.18",
      "2.1.19"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
