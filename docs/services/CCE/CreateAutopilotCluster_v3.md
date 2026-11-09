# CreateAutopilotCluster

该API用于创建一个空集群（即只有控制节点Master，没有工作节点Node）。


>   - 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。
>   - 调用该接口创建集群时，默认不安装ICAgent，若需安装ICAgent，可在请求Body参数的annotations中加入"cluster.install.addons.external/install":"[{"addonTemplateName":"icagent"}]"的集群注解，将在创建集群时自动安装ICAgent。ICAgent是应用性能管理APM的采集代理，运行在应用所在的服务器上，用于实时采集探针所获取的数据，安装ICAgent是使用应用性能管理APM的前提。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /autopilot/v3/projects/{{project_id}}/clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --apiVersion
    required    string    body    API版本，固定值“v3”，该值不可修改。
  --kind
    required    string    body    API类型，固定值“Cluster”或“cluster”，该值不可修改。
  --metadata.name
    required    string    body    集群名称。
    
    命名规则：以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围4-128位，且不能以中划线(-)结尾。
  --spec.containerNetwork.mode
    required    string    body    容器网络类型
    - eni：云原生网络2.0，深度整合VPC原生ENI弹性网卡能力，采用VPC网段分配容器地址，支持ELB直通容器，享有高性能，创建集群时指定。
  --spec.eniNetwork.subnets.[N].subnetID
    required    string    body    用于创建控制节点的subnet的IPv4子网ID(暂不支持IPv6)。获取方法如下：
    
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找IPv4子网ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询。
      [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)](tag:hws)
      [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)](tag:hws_hk)
  --spec.flavor
    required    string    body    集群规格，cce.autopilot.cluster
  --spec.hostNetwork.subnet
    required    string    body    用于创建控制节点的subnet的网络ID。获取方法如下：
    
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询。
      [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)](tag:hws)
      [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)](tag:hws_hk)
  --spec.hostNetwork.vpc
    required    string    body    用于创建控制节点的VPC的ID。
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    - 方法2：通过虚拟私有云服务的API接口查询。
      [链接请参见[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html)](tag:hws)
      [链接请参见[查询VPC列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_api01_0003.html)](tag:hws_hk)
  --metadata.alias
    optional    string    body    集群显示名，用于在 CCE 界面显示，该名称创建后可修改。
    
    命名规则：以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围4-128位，且不能以中划线(-)结尾。
    
    显示名和其他集群的名称、显示名不可以重复。
    
    在创建集群、更新集群请求体中，集群显示名alias未指定或取值为空，表示与集群名称name一致。在查询集群等响应体中，集群显示名alias将必然返回，未配置时将返回集群名称name。
  --metadata.annotations.{*}
    optional    string    body    集群注解，由key/value组成：
    
    ```
    "annotations": {
       "key1" : "value1",
       "key2" : "value2"
    }
    ```
    
    >    - Annotations不用于标识和选择对象。Annotations中的元数据可以是small或large，structured或unstructured，并且可以包括标签不允许使用的字符。
    >    - 该字段不会被数据库保存，当前仅用于指定集群待安装插件。
  --metadata.creationTimestamp
    optional    string    body    集群创建时间
  --metadata.labels.{*}
    optional    string    body    集群标签，key/value对格式。
    
    >  该字段值由系统自动生成，用于升级时前端识别集群支持的特性开关，用户指定无效。
  --metadata.uid
    optional    string    body    集群ID，资源唯一标识，创建成功后自动生成，填写无效。在创建包周期集群时，响应体不返回集群ID。
  --metadata.updateTimestamp
    optional    string    body    集群更新时间
  --spec.authentication.mode
    optional    string    body    集群认证模式。默认取值为“rbac”。
  --spec.az
    optional    string    body    可用区（仅查询返回字段）。
    
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/endpoint?CCE)](tag:hws)
    
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/intl/zh-cn/endpoint?CCE)](tag:hws_hk)
  --spec.billingMode
    optional    integer    body    集群的计费方式。
    - 0: 按需计费
    
    默认为“按需计费”。
  --spec.category
    optional    string    body    集群类别。
  --spec.clusterTags.[N].key
    optional    string    body    Key值。
    - 不能为空，最多支持128个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
    - 不能以"\_sys\_"开头
  --spec.clusterTags.[N].value
    optional    string    body    Value值。
    - 可以为空但不能缺省，最多支持255个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
  --spec.configurationsOverride.[N].configurations.[N].name
    optional    string    body    组件配置项名称
  --spec.configurationsOverride.[N].configurations.[N].value
    optional    object    body    组件配置项值
  --spec.configurationsOverride.[N].name
    optional    string    body    组件名称
  --spec.customSan.[N]
    optional    array<string>    body    集群的API Server服务端证书中的自定义SAN（Subject Alternative Name）字段，遵从SSL标准X509定义的格式规范。
    
    1. 不允许出现同名重复。
    2. 格式符合IP和域名格式。
    
    示例:
    ```
    SAN 1: DNS Name=example.com
    SAN 2: DNS Name=www.example.com
    SAN 3: DNS Name=example.net
    SAN 4: IP Address=93.184.216.34
    ```
  --spec.deletionProtection
    optional    boolean    body    **参数解释：**
    集群删除保护，如果开启后用户将无法删除该集群。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 开启集群删除保护
    - false: 关闭集群删除保护
    
    **默认取值：**
    默认false
  --spec.description
    optional    string    body    集群描述，对于集群使用目的的描述，可根据实际情况自定义，默认为空。集群创建成功后可通过接口[更新指定的集群](cce_02_0240.xml)来做出修改，也可在CCE控制台中对应集群的“集群详情”下的“描述”处进行修改。仅支持utf-8编码。
  --spec.enableAutopilot
    optional    boolean    body    是否为Autopilot集群。
  --spec.enableDistMgt
    optional    boolean    body    **参数解释：**
    集群开启对分布式云支持。
    **约束限制：**
    目前只有Turbo集群支持。
    **取值范围：**
    - true: 开启对分布式云支持
    - false: 关闭对分布式云支持
    
    **默认取值：**
    默认false
  --spec.enableMasterVolumeEncryption
    optional    boolean    body    **参数解释：**
    集群控制节点系统盘、数据盘加密。默认使用AES_256加密算法。CCE、Turbo集群1.25及以上版本开始支持。
    **约束限制：**
    集群创建后不支持修改。开启后存在一定的磁盘读写性能损耗。
    **取值范围：**
    - true: 开启控制节点磁盘加密
    - false: 关闭控制节点磁盘加密
    
    **默认取值：**
    默认false
  --spec.enableSWRImageAccess
    optional    boolean    body    集群是否配置镜像访问。为确保您的集群节点可以从容器镜像服务中拉取镜像，默认使用所选VPC中已有的SWR和OBS终端节点，否则将会为您自动新建SWR和OBS终端节点。
  --spec.enableSnat
    optional    boolean    body    集群是否配置SNAT。开启后您的集群可以通过NAT网关访问公网，默认使用所选的VPC中已有的NAT网关，否则系统将会为您自动创建一个默认规格的NAT网关并绑定弹性公网IP，自动配置SNAT规则。
  --spec.extendParam.enterpriseProjectId
    optional    string    body    集群所属的企业项目ID。
    >   - 需要开通企业项目功能后才可配置企业项目。
    >   - 集群所属的企业项目与集群下所关联的其他云服务资源所属的企业项目必须保持一致。
  --spec.extendParam.upgradefrom
    optional    string    body    记录集群通过何种升级方式升级到当前版本。
  --spec.ipv6enable
    optional    boolean    body    集群是否使用IPv6模式。
  --spec.kubeProxyMode
    optional    string    body    服务转发模式：
    
    - iptables：社区传统的kube-proxy模式，完全以iptables规则的方式来实现service负载均衡。该方式最主要的问题是在服务多的时候产生太多的iptables规则，非增量式更新会引入一定的时延，大规模情况下有明显的性能问题。
    
    > 默认使用iptables转发模式。
  --spec.kubernetesSvcIpRange
    optional    string    body    服务网段参数，kubernetes clusterIP取值范围。创建集群时如若未传参，默认为"10.247.0.0/16"。该参数废弃中，推荐使用新字段serviceNetwork，包含IPv4服务网段。
  --spec.platformVersion
    optional    string    body    CCE集群平台版本号，表示集群版本(version)下的内部版本。用于跟踪某一集群版本内的迭代，集群版本内唯一，跨集群版本重新计数。不支持用户指定，集群创建时自动选择对应集群版本的最新平台版本。
    
    platformVersion格式为：cce.X.Y
    - X: 表示内部特性版本。集群版本中特性或者补丁修复，或者OS支持等变更场景。其值从1开始单调递增。
    - Y: 表示内部特性版本的补丁版本。仅用于特性版本上线后的软件包更新，不涉及其他修改。其值从0开始单调递增。
  --spec.serviceNetwork.IPv4CIDR
    optional    string    body    kubernetes clusterIP IPv4 CIDR取值范围。创建集群时若未传参，默认为"10.247.0.0/16"。
  --spec.type
    optional    string    body    集群Master节点架构：
    
    - VirtualMachine：Master节点为x86架构服务器
  --spec.version
    optional    string    body    集群版本，与Kubernetes社区基线版本保持一致，建议选择最新版本。
    
    在CCE控制台支持创建两种最新版本的集群。可登录CCE控制台创建集群，在“版本”处获取到集群版本。
    其它集群版本，当前仍可通过api创建，但后续会逐渐下线，具体下线策略请关注CCE官方公告。
    
    >    - 若不配置，默认创建最新版本的集群。
  --status.deleteOption
    optional    object    body    删除配置状态（仅删除请求响应包含）
  --status.deleteStatus
    optional    object    body    删除状态信息（仅删除请求响应包含）
  --status.endpoints.[N].type
    optional    string    body    集群访问地址的类型
    - Internal：用户子网内访问的地址
    - External：公网访问的地址
  --status.endpoints.[N].url
    optional    string    body    集群中 kube-apiserver 的访问地址
  --status.isLocked
    optional    boolean    body    CBC资源锁定
  --status.jobID
    optional    string    body    任务ID,集群当前状态关联的任务ID。当前支持:
    - 创建集群时返回关联的任务ID，可通过任务ID查询创建集群的附属任务信息；
    - 删除集群或者删除集群失败时返回关联的任务ID，此字段非空时，可通过任务ID查询删除集群的附属任务信息。
    > 任务信息具有一定时效性，仅用于短期跟踪任务进度，请勿用于集群状态判断等额外场景。
  --status.lockScene
    optional    string    body    CBC资源锁定场景
  --status.lockSource
    optional    string    body    锁定资源
  --status.lockSourceId
    optional    string    body    锁定的资源ID
  --status.message
    optional    string    body    集群变为当前状态的原因的详细信息，在集群在非“Available”状态下时，会返回此参数。
  --status.phase
    optional    string    body    集群状态，取值如下
    - Available：可用，表示集群处于正常状态。
    - Unavailable：不可用，表示集群异常，需手动删除。
    - Creating：创建中，表示集群正处于创建过程中。
    - Deleting：删除中，表示集群正处于删除过程中。
    - Upgrading：升级中，表示集群正处于升级过程中。
    - RollingBack：回滚中，表示集群正处于回滚过程中。
    - RollbackFailed：回滚异常，表示集群回滚异常。
    - Error：错误，表示集群资源异常，可尝试手动删除。
  --status.reason
    optional    string    body    集群变为当前状态的原因，在集群在非“Available”状态下时，会返回此参数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCE CreateAutopilotCluster/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreateAutopilotCluster/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "alias": "string",
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "string",
      "labels": {
        "{*}": "value"
      },
      "name": "string",
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "authentication": {
        "mode": "string"
      },
      "az": "string",
      "billingMode": 0,
      "category": "Turbo",
      "clusterTags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "configurationsOverride": [
        {
          "configurations": [
            {
              "name": "string",
              "value": {}
            }
          ],
          "name": "string"
        }
      ],
      "containerNetwork": {
        "mode": "eni"
      },
      "customSan": [
        {}
      ],
      "deletionProtection": true,
      "description": "string",
      "enableAutopilot": true,
      "enableDistMgt": true,
      "enableMasterVolumeEncryption": true,
      "enableSWRImageAccess": true,
      "enableSnat": true,
      "eniNetwork": {
        "subnets": [
          {
            "subnetID": "string"
          }
        ]
      },
      "extendParam": {
        "enterpriseProjectId": "string",
        "upgradefrom": "string"
      },
      "flavor": "string",
      "hostNetwork": {
        "subnet": "string",
        "vpc": "string"
      },
      "ipv6enable": true,
      "kubeProxyMode": "iptables",
      "kubernetesSvcIpRange": "string",
      "platformVersion": "string",
      "serviceNetwork": {
        "IPv4CIDR": "string"
      },
      "type": "VirtualMachine",
      "version": "string"
    },
    "status": {
      "deleteOption": {},
      "deleteStatus": {},
      "endpoints": [
        {
          "type": "string",
          "url": "string"
        }
      ],
      "isLocked": true,
      "jobID": "string",
      "lockScene": "string",
      "lockSource": "string",
      "lockSourceId": "string",
      "message": "string",
      "phase": "string",
      "reason": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCE CreateAutopilotCluster/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  kind
    string    API类型，固定值“Cluster”或“cluster”，该值不可修改。
  apiVersion
    string    API版本，固定值“v3”，该值不可修改。
  metadata.name
    string    集群名称。
    
    命名规则：以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围4-128位，且不能以中划线(-)结尾。
  metadata.uid
    string    集群ID，资源唯一标识，创建成功后自动生成，填写无效。在创建包周期集群时，响应体不返回集群ID。
  metadata.alias
    string    集群显示名，用于在 CCE 界面显示，该名称创建后可修改。
    
    命名规则：以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围4-128位，且不能以中划线(-)结尾。
    
    显示名和其他集群的名称、显示名不可以重复。
    
    在创建集群、更新集群请求体中，集群显示名alias未指定或取值为空，表示与集群名称name一致。在查询集群等响应体中，集群显示名alias将必然返回，未配置时将返回集群名称name。
  metadata.annotations.{*}
    string    集群注解，由key/value组成：
    
    ```
    "annotations": {
       "key1" : "value1",
       "key2" : "value2"
    }
    ```
    
    >    - Annotations不用于标识和选择对象。Annotations中的元数据可以是small或large，structured或unstructured，并且可以包括标签不允许使用的字符。
    >    - 该字段不会被数据库保存，当前仅用于指定集群待安装插件。
  metadata.labels.{*}
    string    集群标签，key/value对格式。
    
    >  该字段值由系统自动生成，用于升级时前端识别集群支持的特性开关，用户指定无效。
  metadata.creationTimestamp
    string    集群创建时间
  metadata.updateTimestamp
    string    集群更新时间
  spec.category
    string    集群类别。
  spec.type
    string    集群Master节点架构：
    
    - VirtualMachine：Master节点为x86架构服务器
  spec.flavor
    string    集群规格，cce.autopilot.cluster
  spec.version
    string    集群版本，与Kubernetes社区基线版本保持一致，建议选择最新版本。
    
    在CCE控制台支持创建两种最新版本的集群。可登录CCE控制台创建集群，在“版本”处获取到集群版本。
    其它集群版本，当前仍可通过api创建，但后续会逐渐下线，具体下线策略请关注CCE官方公告。
    
    >    - 若不配置，默认创建最新版本的集群。
  spec.platformVersion
    string    CCE集群平台版本号，表示集群版本(version)下的内部版本。用于跟踪某一集群版本内的迭代，集群版本内唯一，跨集群版本重新计数。不支持用户指定，集群创建时自动选择对应集群版本的最新平台版本。
    
    platformVersion格式为：cce.X.Y
    - X: 表示内部特性版本。集群版本中特性或者补丁修复，或者OS支持等变更场景。其值从1开始单调递增。
    - Y: 表示内部特性版本的补丁版本。仅用于特性版本上线后的软件包更新，不涉及其他修改。其值从0开始单调递增。
  spec.description
    string    集群描述，对于集群使用目的的描述，可根据实际情况自定义，默认为空。集群创建成功后可通过接口[更新指定的集群](cce_02_0240.xml)来做出修改，也可在CCE控制台中对应集群的“集群详情”下的“描述”处进行修改。仅支持utf-8编码。
  spec.customSan.[N]
    array<string>    集群的API Server服务端证书中的自定义SAN（Subject Alternative Name）字段，遵从SSL标准X509定义的格式规范。
    
    1. 不允许出现同名重复。
    2. 格式符合IP和域名格式。
    
    示例:
    ```
    SAN 1: DNS Name=example.com
    SAN 2: DNS Name=www.example.com
    SAN 3: DNS Name=example.net
    SAN 4: IP Address=93.184.216.34
    ```
  spec.enableSnat
    boolean    集群是否配置SNAT。开启后您的集群可以通过NAT网关访问公网，默认使用所选的VPC中已有的NAT网关，否则系统将会为您自动创建一个默认规格的NAT网关并绑定弹性公网IP，自动配置SNAT规则。
  spec.enableSWRImageAccess
    boolean    集群是否配置镜像访问。为确保您的集群节点可以从容器镜像服务中拉取镜像，默认使用所选VPC中已有的SWR和OBS终端节点，否则将会为您自动新建SWR和OBS终端节点。
  spec.enableAutopilot
    boolean    是否为Autopilot集群。
  spec.ipv6enable
    boolean    集群是否使用IPv6模式。
  spec.hostNetwork.vpc
    string    用于创建控制节点的VPC的ID。
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    - 方法2：通过虚拟私有云服务的API接口查询。
      [链接请参见[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html)](tag:hws)
      [链接请参见[查询VPC列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_api01_0003.html)](tag:hws_hk)
  spec.hostNetwork.subnet
    string    用于创建控制节点的subnet的网络ID。获取方法如下：
    
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询。
      [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)](tag:hws)
      [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)](tag:hws_hk)
  spec.containerNetwork.mode
    string    容器网络类型
    - eni：云原生网络2.0，深度整合VPC原生ENI弹性网卡能力，采用VPC网段分配容器地址，支持ELB直通容器，享有高性能，创建集群时指定。
  spec.eniNetwork.subnets.[N].subnetID
    string    用于创建控制节点的subnet的IPv4子网ID(暂不支持IPv6)。获取方法如下：
    
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找IPv4子网ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询。
      [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)](tag:hws)
      [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)](tag:hws_hk)
  spec.serviceNetwork.IPv4CIDR
    string    kubernetes clusterIP IPv4 CIDR取值范围。创建集群时若未传参，默认为"10.247.0.0/16"。
  spec.authentication.mode
    string    集群认证模式。默认取值为“rbac”。
  spec.billingMode
    integer    集群的计费方式。
    - 0: 按需计费
    
    默认为“按需计费”。
  spec.kubernetesSvcIpRange
    string    服务网段参数，kubernetes clusterIP取值范围。创建集群时如若未传参，默认为"10.247.0.0/16"。该参数废弃中，推荐使用新字段serviceNetwork，包含IPv4服务网段。
  spec.clusterTags.[N].key
    string    Key值。
    - 不能为空，最多支持128个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
    - 不能以"\_sys\_"开头
  spec.clusterTags.[N].value
    string    Value值。
    - 可以为空但不能缺省，最多支持255个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
  spec.kubeProxyMode
    string    服务转发模式：
    
    - iptables：社区传统的kube-proxy模式，完全以iptables规则的方式来实现service负载均衡。该方式最主要的问题是在服务多的时候产生太多的iptables规则，非增量式更新会引入一定的时延，大规模情况下有明显的性能问题。
    
    > 默认使用iptables转发模式。
  spec.az
    string    可用区（仅查询返回字段）。
    
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/endpoint?CCE)](tag:hws)
    
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/intl/zh-cn/endpoint?CCE)](tag:hws_hk)
  spec.extendParam.enterpriseProjectId
    string    集群所属的企业项目ID。
    >   - 需要开通企业项目功能后才可配置企业项目。
    >   - 集群所属的企业项目与集群下所关联的其他云服务资源所属的企业项目必须保持一致。
  spec.extendParam.upgradefrom
    string    记录集群通过何种升级方式升级到当前版本。
  spec.enableMasterVolumeEncryption
    boolean    **参数解释：**
    集群控制节点系统盘、数据盘加密。默认使用AES_256加密算法。CCE、Turbo集群1.25及以上版本开始支持。
    **约束限制：**
    集群创建后不支持修改。开启后存在一定的磁盘读写性能损耗。
    **取值范围：**
    - true: 开启控制节点磁盘加密
    - false: 关闭控制节点磁盘加密
    
    **默认取值：**
    默认false
  spec.enableDistMgt
    boolean    **参数解释：**
    集群开启对分布式云支持。
    **约束限制：**
    目前只有Turbo集群支持。
    **取值范围：**
    - true: 开启对分布式云支持
    - false: 关闭对分布式云支持
    
    **默认取值：**
    默认false
  spec.deletionProtection
    boolean    **参数解释：**
    集群删除保护，如果开启后用户将无法删除该集群。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 开启集群删除保护
    - false: 关闭集群删除保护
    
    **默认取值：**
    默认false
  spec.configurationsOverride.[N].name
    string    组件名称
  spec.configurationsOverride.[N].configurations.[N].name
    string    组件配置项名称
  spec.configurationsOverride.[N].configurations.[N].value
    object    组件配置项值
  status.phase
    string    集群状态，取值如下
    - Available：可用，表示集群处于正常状态。
    - Unavailable：不可用，表示集群异常，需手动删除。
    - Creating：创建中，表示集群正处于创建过程中。
    - Deleting：删除中，表示集群正处于删除过程中。
    - Upgrading：升级中，表示集群正处于升级过程中。
    - RollingBack：回滚中，表示集群正处于回滚过程中。
    - RollbackFailed：回滚异常，表示集群回滚异常。
    - Error：错误，表示集群资源异常，可尝试手动删除。
  status.jobID
    string    任务ID,集群当前状态关联的任务ID。当前支持:
    - 创建集群时返回关联的任务ID，可通过任务ID查询创建集群的附属任务信息；
    - 删除集群或者删除集群失败时返回关联的任务ID，此字段非空时，可通过任务ID查询删除集群的附属任务信息。
    > 任务信息具有一定时效性，仅用于短期跟踪任务进度，请勿用于集群状态判断等额外场景。
  status.reason
    string    集群变为当前状态的原因，在集群在非“Available”状态下时，会返回此参数。
  status.message
    string    集群变为当前状态的原因的详细信息，在集群在非“Available”状态下时，会返回此参数。
  status.endpoints.[N].url
    string    集群中 kube-apiserver 的访问地址
  status.endpoints.[N].type
    string    集群访问地址的类型
    - Internal：用户子网内访问的地址
    - External：公网访问的地址
  status.isLocked
    boolean    CBC资源锁定
  status.lockScene
    string    CBC资源锁定场景
  status.lockSource
    string    锁定资源
  status.lockSourceId
    string    锁定的资源ID
  status.deleteOption
    object    删除配置状态（仅删除请求响应包含）
  status.deleteStatus
    object    删除状态信息（仅删除请求响应包含）
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "apiVersion": "v3",
  "kind": "Cluster",
  "metadata": {
    "annotations": {
      "jobid": "e1c49157-2270-11ef-a160-0255ac100100",
      "resourceJobId": "e18fa26f-2270-11ef-a160-0255ac100100"
    },
    "creationTimestamp": "2024-06-04 12:49:28.773718231 +0000 UTC",
    "name": "test-cluster-autopilot",
    "uid": "e18f8b25-2270-11ef-a160-0255ac100100",
    "updateTimestamp": "2024-06-04 12:49:28.773718305 +0000 UTC"
  },
  "spec": {
    "authentication": {
      "mode": "rbac"
    },
    "billingMode": 0,
    "category": "Turbo",
    "containerNetwork": {
      "mode": "eni"
    },
    "enableSWRImageAccess": true,
    "enableSnat": true,
    "eniNetwork": {
      "subnets": [
        {
          "subnetID": "186f9322-50c5-4e5a-91e3-47da86959afc"
        }
      ]
    },
    "extendParam": {
      "enterpriseProjectId": "0"
    },
    "flavor": "cce.autopilot.cluster",
    "hostNetwork": {
      "subnet": "3b18c2d5-b352-4f59-b421-c2d2d48a1333",
      "vpc": "c6549063-d459-4ae1-9550-b5fec6741b0f"
    },
    "kubeProxyMode": "iptables",
    "kubernetesSvcIpRange": "10.247.0.0/16",
    "platformVersion": "cce.4.0",
    "serviceNetwork": {
      "IPv4CIDR": "10.247.0.0/16"
    },
    "type": "VirtualMachine",
    "version": "v1.28"
  },
  "status": {
    "jobID": "e1c49157-2270-11ef-a160-0255ac100100",
    "phase": "Creating"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
