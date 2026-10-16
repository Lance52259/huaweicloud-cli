# ShowAddonInstance

获取插件实例详情。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/addons/{{id}}`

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
  --cluster_id
    optional    string    query    **参数解释**：
    集群ID（废弃中），获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CCE ShowAddonInstance/v3 --cli-profile=profileName --id=value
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
    "creationTimestamp": "2019-04-03T03:25:34Z",
    "name": "gpu-beta",
    "uid": "24b23108-55c0-11e9-926f-0255ac101a31",
    "updateTimestamp": "2019-04-03T03:25:34Z"
  },
  "spec": {
    "addonTemplateLabels": [
      "Accelerator"
    ],
    "addonTemplateLogo": "",
    "addonTemplateName": "gpu-beta",
    "addonTemplateType": "helm",
    "clusterID": "0c0e4a63-5539-11e9-95f7-0255ac10177e",
    "description": "A device plugin for nvidia.com/gpu resource on nvidia driver",
    "values": {
      "basic": {
        "rbac_enabled": true,
        "swr_addr": "100.125.6.246:20202",
        "swr_user": "hwofficial"
      }
    },
    "version": "1.0.0"
  },
  "status": {
    "Reason": "",
    "currentVersion": {
      "creationTimestamp": "2018-10-23T13:14:55Z",
      "input": {
        "basic": {
          "swr_addr": "100.125.6.246:20202",
          "swr_user": "hwofficial"
        },
        "parameters": {}
      },
      "stable": true,
      "supportVersions": null,
      "translate": {
        "en_US": {
          "addon": {
            "changeLog": "A device plugin for nvidia.com/gpu resource on nvidia driver",
            "description": "A device plugin for nvidia.com/gpu resource on nvidia driver"
          }
        },
        "zh_CN": {
          "addon": {
            "changeLog": "",
            "description": ""
          }
        }
      },
      "updateTimestamp": "2018-12-07T09:40:24Z",
      "version": "1.0.0"
    },
    "message": "",
    "status": "installing",
    "targetVersions": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
