# CreateAutopilotAddonInstance

根据提供的插件模板，安装插件实例。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /autopilot/v3/addons`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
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

1. 执行 `hcloud CCE CreateAutopilotAddonInstance/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreateAutopilotAddonInstance/v3 --skeleton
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
  }
}
```

```bash
hcloud CCE CreateAutopilotAddonInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "apiVersion": "v3",
  "kind": "Addon",
  "metadata": {
    "alias": "coredns",
    "creationTimestamp": "2022-03-22T02:06:41Z",
    "name": "coredns",
    "uid": "b748aaea-a984-11ec-987b-0255ac1000bc",
    "updateTimestamp": "2022-03-22T02:06:41Z"
  },
  "spec": {
    "addonTemplateLabels": [
      "ServiceDiscovery"
    ],
    "addonTemplateLogo": "",
    "addonTemplateName": "coredns",
    "addonTemplateType": "helm",
    "clusterID": "1b2ec02d-a3b2-11ec-b0d0-0255ac100099",
    "description": "CoreDNS is a DNS server that chains plugins and provides Kubernetes DNS Services",
    "values": {
      "basic": {
        "cluster_ip": "10.247.3.10",
        "image_version": "1.17.15",
        "platform": "linux-amd64",
        "rbac_enabled": true,
        "swr_addr": "",
        "swr_user": "hwofficial"
      },
      "custom": {
        "cluster_id": "1b2ec02d-a3b2-11ec-b0d0-0255ac100099",
        "stub_domains": {},
        "tenant_id": "0504201b6c80256b2f08c0099f0c8fe4",
        "upstream_nameservers": []
      },
      "flavor": {
        "name": 2500,
        "replicas": 2,
        "resources": [
          {
            "limitsCpu": "500m",
            "limitsMem": "512Mi",
            "name": "coredns",
            "requestsCpu": "500m",
            "requestsMem": "512Mi"
          }
        ]
      }
    },
    "version": "1.17.15"
  },
  "status": {
    "Reason": "",
    "currentVersion": {
      "creationTimestamp": "2021-12-14T13:43:15Z",
      "input": {
        "basic": {
          "cluster_ip": "10.247.3.10",
          "image_version": "1.17.15",
          "platform": "linux-amd64",
          "swr_addr": "",
          "swr_user": "hwofficial"
        },
        "parameters": {
          "custom": {
            "stub_domains": "",
            "upstream_nameservers": ""
          },
          "flavor1": {
            "name": 2500,
            "replicas": 2,
            "resources": [
              {
                "limitsCpu": "500m",
                "limitsMem": "512Mi",
                "name": "coredns",
                "requestsCpu": "500m",
                "requestsMem": "512Mi"
              }
            ]
          },
          "flavor2": {
            "name": 5000,
            "replicas": 2,
            "resources": [
              {
                "limitsCpu": "1000m",
                "limitsMem": "1024Mi",
                "name": "coredns",
                "requestsCpu": "1000m",
                "requestsMem": "1024Mi"
              }
            ]
          },
          "flavor3": {
            "name": 10000,
            "replicas": 2,
            "resources": [
              {
                "limitsCpu": "2000m",
                "limitsMem": "2048Mi",
                "name": "coredns",
                "requestsCpu": "2000m",
                "requestsMem": "2048Mi"
              }
            ]
          },
          "flavor4": {
            "name": 20000,
            "replicas": 4,
            "resources": [
              {
                "limitsCpu": "2000m",
                "limitsMem": "2048Mi",
                "name": "coredns",
                "requestsCpu": "2000m",
                "requestsMem": "2048Mi"
              }
            ]
          }
        }
      },
      "stable": true,
      "supportVersions": null,
      "translate": {
        "en_US": {
          "addon": {
            "changeLog": "Supported CCE clusters of v1.21.",
            "description": "CoreDNS is a DNS server that chains plugins and provides Kubernetes DNS Services"
          },
          "description": {
            "Parameters.custom.stub_domains": "The target nameserver may itself be a Kubernetes service. For instance, you can run your own copy of dnsmasq to export custom DNS names into the ClusterDNS namespace, a JSON map using a DNS suffix key (e.g. “acme.local”) and a value consisting of a JSON array of DNS IPs.",
            "Parameters.custom.upstream_nameservers": "If specified, then the values specified replace the nameservers taken by default from the node’s /etc/resolv.conf. Limits:a maximum of three upstream nameservers can be specified, A JSON array of DNS IPs.",
            "Parameters.flavor1.description": "Concurrent domain name resolution ability  -  External domain name：2500 qps,  Internal domain name：10000 qps",
            "Parameters.flavor1.name": 2500,
            "Parameters.flavor2.description": "Concurrent domain name resolution ability  -  External domain name：5000 qps, Internal domain name：20000 qps",
            "Parameters.flavor2.name": 5000,
            "Parameters.flavor3.description": "Concurrent domain name resolution ability  -  External domain name：10000 qps, Internal domain name：40000 qps",
            "Parameters.flavor3.name": 10000,
            "Parameters.flavor4.description": "Concurrent domain name resolution ability  -  External domain name：20000 qps, Internal domain name：80000 qps",
            "Parameters.flavor4.name": 20000
          },
          "key": {
            "Parameters.custom.stub_domains": "stub domain",
            "Parameters.custom.upstream_nameservers": "upstream nameservers"
          }
        },
        "fr_FR": {
          "addon": {
            "changeLog": "Prise en charge du cluster 1.21.",
            "description": "Un serveur DNS qui enchaîne les plug-ins et fournit des services DNS Kubernetes."
          },
          "description": {
            "Parameters.custom.stub_domains": "Le serveur de noms cible peut lui-même être un service Kubernetes. Par exemple, vous pouvez exécuter votre propre copie de dnsmasq pour exporter des noms DNS personnalisés dans l'espace de noms ClusterDNS, une carte JSON à l'aide d'une clé de suffixe DNS (par exemple, «acme.local») et une valeur constituée d'un tableau JSON d'adresses IP DNS.",
            "Parameters.custom.upstream_nameservers": "Si spécifié, les valeurs spécifiées remplacent les serveurs de noms pris par défaut dans le fichier /etc/resolv.conf du nœud. Limites: un maximum de trois serveurs de noms en amont peuvent être spécifiés, un tableau JSON d'adresses IP DNS.",
            "Parameters.flavor1.description": "Capacité de résolution de nom de domaine simultanée - Nom de domaine externe: 2500 qps, Nom de domaine interne: 10000 qp",
            "Parameters.flavor1.name": 2500,
            "Parameters.flavor2.description": "Capacité de résolution de nom de domaine simultanée - Nom de domaine externe: 5000 qps, Nom de domaine interne: 20000 qp",
            "Parameters.flavor2.name": 5000,
            "Parameters.flavor3.description": "Capacité de résolution de nom de domaine simultanée - Nom de domaine externe: 10000 qps, Nom de domaine interne: 40000 qp",
            "Parameters.flavor3.name": 10000,
            "Parameters.flavor4.description": "Capacité de résolution de nom de domaine simultanée - Nom de domaine externe: 20000 qps, Nom de domaine interne: 80000 qp",
            "Parameters.flavor4.name": 20000
          },
          "key": {
            "Parameters.custom.stub_domains": "stub domain",
            "Parameters.custom.upstream_nameservers": "serveurs de noms en amont"
          }
        },
        "zh_CN": {
          "addon": {
            "changeLog": "",
            "description": ""
          },
          "description": {
            "Parameters.custom.stub_domains": "",
            "Parameters.custom.upstream_nameservers": "",
            "Parameters.flavor1.description": "",
            "Parameters.flavor1.name": 2500,
            "Parameters.flavor2.description": "",
            "Parameters.flavor2.name": 5000,
            "Parameters.flavor3.description": "",
            "Parameters.flavor3.name": 10000,
            "Parameters.flavor4.description": "",
            "Parameters.flavor4.name": 20000
          },
          "key": {
            "Parameters.custom.stub_domains": "",
            "Parameters.custom.upstream_nameservers": ""
          }
        }
      },
      "updateTimestamp": "2022-01-11T14:32:10Z",
      "version": "1.17.15"
    },
    "message": "",
    "status": "installing",
    "targetVersions": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
