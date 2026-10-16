# UpdateAddonInstance

更新插件实例的功能。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`PUT /api/v3/addons/{{id}}`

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
  --apiVersion
    required    string    body    **参数解释**：
    API版本，固定值"v3"，该值不可修改，该字段传入无效。
    **约束限制**：
    该值不可修改
    **取值范围**：
    - v3
    
    **默认取值**：
    v3
  --kind
    required    string    body    **参数解释**：
    API类型，固定值"Addon"，该值不可修改，该字段传入无效。
    **约束限制**：
    该值不可修改
    **取值范围**：
    - Addon
    
    **默认取值**：
    Addon
  --spec.addonTemplateName
    required    string    body    **参数解释**：
    待安装插件模板名称，如coredns。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.clusterID
    required    string    body    **参数解释**：
    集群ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.values.{*}
    required    object    body    **参数解释**：
    插件模板安装参数（各插件不同），升级插件时需要填写全量安装参数，未填写参数将使用插件模板中的默认值，当前插件安装参数可通过查询插件实例接口获取。[安装参数请参考[插件实例字段说明](https://support.huaweicloud.com/api-cce/cce_02_0366.html)。](tag:hws)[安装参数请参考[插件实例字段说明](https://support.huaweicloud.com/intl/zh-cn/api-cce/cce_02_0366.html)。](tag:hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.alias
    optional    string    body    **参数解释**：
    插件别名。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.annotations.{*}
    optional    string    body    **参数解释**：
    插件注解，由key/value组成。
    **约束限制**：
    不涉及
    **取值范围**：
    - 安装时固定值为{"addon.install/type":"install"}
    - 升级时固定值为{"addon.upgrade/type":"upgrade"}
    
    **默认取值**：
    不涉及
  --metadata.creationTimestamp
    optional    string    body    **参数解释**：
    创建时间，创建成功后系统自动生成，填写无效。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.labels.{*}
    optional    string    body    **参数解释**：
    插件标签，key/value对格式，接口保留字段，填写不会生效。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.name
    optional    string    body    **参数解释**：
    插件名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.uid
    optional    string    body    **参数解释**：
    插件实例唯一ID标识，创建成功后系统自动生成。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.updateTimestamp
    optional    string    body    **参数解释**：
    更新时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.version
    optional    string    body    **参数解释**：
    待安装、升级插件的版本号，例如1.0.0。
    **约束限制**：
    - 安装：该参数非必传，如果不传，匹配集群支持的最新版本。
    - 升级：该参数必传，需指定版本号。
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE UpdateAddonInstance/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UpdateAddonInstance/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "metadata": {
      "alias": "value",
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "value",
      "labels": {
        "{*}": "value"
      },
      "name": "value",
      "uid": "value",
      "updateTimestamp": "value"
    },
    "spec": {
      "addonTemplateName": "value",
      "clusterID": "value",
      "values": {
        "{*}": "value"
      },
      "version": "value"
    }
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud CCE UpdateAddonInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    "alias": "gpu",
    "creationTimestamp": "2022-03-22T02:25:57Z",
    "name": "gpu-beta",
    "uid": "684fa9b2-a987-11ec-ba79-0255ac100096",
    "updateTimestamp": "2022-03-22T02:25:57Z"
  },
  "spec": {
    "addonTemplateLabels": [
      "Accelerator"
    ],
    "addonTemplateLogo": "******",
    "addonTemplateName": "gpu-beta",
    "addonTemplateType": "helm",
    "clusterID": "1b2ec02d-a3b2-11ec-b0d0-0255ac100099",
    "description": "A device plugin for nvidia.com/gpu resource on nvidia driver",
    "values": {
      "basic": {
        "device_version": "1.2.10",
        "driver_version": "1.2.10",
        "obs_url": "******",
        "rbac_enabled": true,
        "region": "******",
        "swr_addr": "******",
        "swr_user": "hwofficial"
      },
      "custom": {
        "is_driver_from_nvidia": true,
        "nvidia_driver_download_url": "https://us.download.nvidia.com/tesla/396.37/NVIDIA-Linux-x86_64-396.37.run"
      }
    },
    "version": "1.2.10"
  },
  "status": {
    "Reason": "addon upgrading",
    "currentVersion": {
      "creationTimestamp": "2022-01-11T14:57:44Z",
      "input": {
        "basic": {
          "device_version": "1.2.10",
          "driver_version": "1.2.10",
          "obs_url": "******",
          "region": "******",
          "swr_addr": "******",
          "swr_user": "hwofficial"
        },
        "parameters": {
          "custom": {
            "is_driver_from_nvidia": true,
            "nvidia_driver_download_url": ""
          }
        }
      },
      "stable": true,
      "supportVersions": null,
      "translate": {
        "en_US": {
          "addon": {
            "changeLog": "Supported GPU driver of a new version for CentOS.",
            "description": "A device plugin for nvidia.com/gpu resource on nvidia driver"
          },
          "description": {
            "Parameters.custom.drivers_info.cuda": "CUDA Toolkit",
            "Parameters.custom.drivers_info.product": "Product",
            "Parameters.custom.drivers_info.product_series": "Product Series",
            "Parameters.custom.drivers_info.product_type": "Product Type",
            "Parameters.custom.nvidia_driver_download_url": "Download the nvidia driver accroding to the input link"
          },
          "key": {
            "Parameters.custom.nvidia_driver_download_url": "Nvidia Driver"
          }
        },
        "fr_FR": {
          "addon": {
            "changeLog": "Pilote GPU pris en charge d'une nouvelle version pour CentOS.",
            "description": "Un plug-in de dispositif pour les ressources GPU sur un pilote NVIDIA."
          },
          "description": {
            "Parameters.custom.drivers_info.cuda": "Boîte à outils CUDA",
            "Parameters.custom.drivers_info.product": "Produit",
            "Parameters.custom.drivers_info.product_series": "Serie de produits",
            "Parameters.custom.drivers_info.product_type": "type de produit",
            "Parameters.custom.nvidia_driver_download_url": "Téléchargez le pilote nvidia accroding sur le lien d'entrée"
          },
          "key": {
            "Parameters.custom.nvidia_driver_download_url": "Nvidia Driver"
          }
        },
        "zh_CN": {
          "addon": {
            "changeLog": "",
            "description": ""
          },
          "description": {
            "Parameters.custom.drivers_info.cuda": "CUDA Toolkit",
            "Parameters.custom.drivers_info.product": "",
            "Parameters.custom.drivers_info.product_series": "",
            "Parameters.custom.drivers_info.product_type": "",
            "Parameters.custom.nvidia_driver_download_url": ""
          },
          "key": {
            "Parameters.custom.nvidia_driver_download_url": ""
          }
        }
      },
      "updateTimestamp": "2022-01-11T15:04:37Z",
      "version": "1.2.10"
    },
    "message": "",
    "status": "upgrading",
    "targetVersions": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
