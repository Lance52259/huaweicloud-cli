# ListAddonTemplates

插件模板查询接口，查询插件信息。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/addontemplates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --addon_template_name
    optional    string    query    **参数解释**：
    指定的插件名称或插件别名，不填写则查询列表。
    **约束限制**：
    不涉及
    **取值范围**：
    以字母或数字开头和结尾，支持字母、数字、连字符(-)、下划线(_)和点号(.)，长度范围2~30位。
    **默认取值**：
    不涉及
  --base_update_addon_version
    optional    string    query    含义：可接受的最低升级版本
    
    属性：隐藏参数
  --cluster_id
    optional    string    query    含义：查询的集群
    
    属性：隐藏参数
  --newest
    optional    string    query    含义：是否获取最新插件
    
    属性：隐藏参数
  --version
    optional    string    query    含义：筛选的插件版本
    
    属性：隐藏参数
```

## 请求示例

1. 执行 `hcloud CCE ListAddonTemplates/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE ListAddonTemplates/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "addon_template_name": "value",
    "base_update_addon_version": "value",
    "cluster_id": "value",
    "newest": "value",
    "version": "value"
  }
}
```

```bash
hcloud CCE ListAddonTemplates/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  items.[N].kind
    string    **参数解释**：
    API类型，固定值"Addon"，该值不可修改。
    **约束限制**：
    该值不可修改
    **取值范围**：
    - Addon
    
    **默认取值**：
    Addon
  items.[N].apiVersion
    string    **参数解释**：
    API版本，固定值"v3"，该值不可修改。
    **约束限制**：
    该值不可修改
    **取值范围**：
    - v3
    
    **默认取值**：
    v3
  items.[N].metadata.uid
    string    **参数解释**：
    插件实例唯一ID标识，创建成功后系统自动生成。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].metadata.name
    string    **参数解释**：
    插件名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].metadata.alias
    string    **参数解释**：
    插件别名。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].metadata.labels.{*}
    string    **参数解释**：
    插件标签，key/value对格式，接口保留字段，填写不会生效。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].metadata.annotations.{*}
    string    **参数解释**：
    插件注解，由key/value组成。
    **约束限制**：
    不涉及
    **取值范围**：
    - 安装时固定值为{"addon.install/type":"install"}
    - 升级时固定值为{"addon.upgrade/type":"upgrade"}
    
    **默认取值**：
    不涉及
  items.[N].metadata.updateTimestamp
    string    **参数解释**：
    更新时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].metadata.creationTimestamp
    string    **参数解释**：
    创建时间，创建成功后系统自动生成，填写无效。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.type
    string    **参数解释**：
    插件模板类型。
    **约束限制**：
    不涉及
    **取值范围**：
    - helm：表示使用Helm包进行部署的模板类型
    - static：表示静态模板类型
    
    **默认取值**：
    不涉及
  items.[N].spec.require
    boolean    **参数解释**：
    是否为必安装插件。
    **约束限制**：
    不涉及
    **取值范围**：
    - true：必安装插件
    - false：非必安装插件
    
    **默认取值**：
    不涉及
  items.[N].spec.labels.[N]
    array<string>    **参数解释**：
    模板所属分组。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.logoURL
    string    **参数解释**：
    Logo图片地址。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.readmeURL
    string    **参数解释**：
    插件详情描述及使用说明。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.description
    string    **参数解释**：
    模板描述。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.versions.[N].version
    string    **参数解释**：
    插件版本号。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.versions.[N].input
    object    **参数解释**：
    插件安装参数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.versions.[N].stable
    boolean    **参数解释**：
    是否为稳定版本。
    **约束限制**：
    不涉及
    **取值范围**：
    - true：稳定版本
    - false：非稳定版本
    
    **默认取值**：
    不涉及
  items.[N].spec.versions.[N].translate
    object    **参数解释**：
    供界面使用的翻译信息。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.versions.[N].supportVersions.[N].clusterType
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
  items.[N].spec.versions.[N].supportVersions.[N].clusterVersion.[N]
    array<string>    **参数解释**：
    支持的集群版本（正则表达式）。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.versions.[N].supportVersions.[N].category.[N]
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
  items.[N].spec.versions.[N].creationTimestamp
    string    **参数解释**：
    创建时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.versions.[N].updateTimestamp
    string    **参数解释**：
    更新时间。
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
  "items": [
    {
      "apiVersion": "v3",
      "kind": "Addon",
      "metadata": {
        "alias": "coredns",
        "creationTimestamp": "2018-11-04T16:15:56Z",
        "name": "coredns",
        "uid": "coredns",
        "updateTimestamp": "2022-01-11T14:32:10Z"
      },
      "spec": {
        "description": "CoreDNS is a DNS server that chains plugins and provides Kubernetes DNS Services",
        "labels": [
          "ServiceDiscovery"
        ],
        "logoURL": "",
        "readmeURL": "******/corednscn-readme.md##******/corednsen-readme.md",
        "require": true,
        "type": "helm",
        "versions": [
          {
            "creationTimestamp": "2021-03-18T12:51:05Z",
            "input": {
              "basic": {
                "cluster_ip": "10.247.3.10",
                "ipv6": false,
                "platform": "linux-amd64",
                "swr_addr": "100.125.16.65:20202",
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
            "supportVersions": [
              {
                "category": [
                  "CCE",
                  "Turbo"
                ],
                "clusterType": "VirtualMachine",
                "clusterVersion": [
                  "v1.13.*"
                ]
              },
              {
                "category": [
                  "CCE",
                  "Turbo"
                ],
                "clusterType": "BareMetal",
                "clusterVersion": [
                  "v1.13.*"
                ]
              },
              {
                "category": [
                  "CCE"
                ],
                "clusterType": "ARM64",
                "clusterVersion": [
                  "v1.13.*"
                ]
              }
            ],
            "translate": {
              "en_US": {
                "addon": {
                  "changeLog": "Support for clusters with new version",
                  "description": "CoreDNS is a DNS server that chains plugins and provides Kubernetes DNS Services"
                },
                "description": {
                  "Parameters.custom.stub_domains": "The target nameserver may itself be a Kubernetes service. For instance, you can run your own copy of dnsmasq to export custom DNS names into the ClusterDNS namespace, a JSON map using a DNS suffix key (e.g. “acme.local”) and a value consisting of a JSON array of DNS IPs.",
                  "Parameters.custom.upstream_nameservers": "If specified, then the values specified replace the nameservers taken by default from the node’s /etc/resolv.conf. Limits:a maximum of three upstream nameservers can be specified, A JSON array of DNS IPs.",
                  "Parameters.flavor1.description": "Concurrent domain name resolution ability  - External domain name：2500 qps,  Internal domain name：10000 qps",
                  "Parameters.flavor1.name": 2500,
                  "Parameters.flavor2.description": "Concurrent domain name resolution ability  - External domain name：5000 qps, Internal domain name：20000 qps",
                  "Parameters.flavor2.name": 5000,
                  "Parameters.flavor3.description": "Concurrent domain name resolution ability  - External domain name：10000 qps, Internal domain name：40000 qps",
                  "Parameters.flavor3.name": 10000,
                  "Parameters.flavor4.description": "Concurrent domain name resolution ability  - External domain name：20000 qps, Internal domain name：80000 qps",
                  "Parameters.flavor4.name": 20000
                },
                "key": {
                  "Parameters.custom.stub_domains": "stub domain",
                  "Parameters.custom.upstream_nameservers": "upstream nameservers"
                }
              },
              "fr_FR": {
                "addon": {
                  "changeLog": "Prise en charge des clusters avec une nouvelle version",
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
            "updateTimestamp": "2021-03-18T12:51:05Z",
            "version": "1.13.6"
          }
        ]
      }
    }
  ],
  "kind": "Addon"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
