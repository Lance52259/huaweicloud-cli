# CreateCluster

该API用于创建一个空集群（即只有控制节点Master，没有工作节点Node）。请在调用本接口完成集群创建之后，通过[创建节点](cce_02_0242.xml)添加节点。


>   - 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。
>   - 调用该接口创建集群时，默认不安装ICAgent，若需安装ICAgent，可在请求Body参数的annotations中加入"cluster.install.addons.external/install":"[{"addonTemplateName":"icagent"}]"的集群注解，将在创建集群时自动安装ICAgent。ICAgent是应用性能管理APM的采集代理，运行在应用所在的服务器上，用于实时采集探针所获取的数据，安装ICAgent是使用应用性能管理APM的前提。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters`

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
    required    string    body    容器网络类型（只可选择其一）
    - overlay_l2：容器隧道网络，通过OVS（OpenVSwitch）为容器构建的overlay_l2网络。
    - vpc-router：VPC网络，使用ipvlan和自定义VPC路由为容器构建的Underlay的l2网络。
    [- eni：云原生网络2.0，深度整合VPC原生ENI弹性网卡能力，采用VPC网段分配容器地址，支持ELB直通容器，享有高性能，创建CCE Turbo集群时指定。](tag:hws,hws_hk,dt,hcs,g42,sbc)
  --spec.hostNetwork.subnet
    required    string    body    **参数解释：**
    用于创建节点的子网的网络ID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询，获取响应中neutron_network_id字段的值。
      [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。](tag:hws)
      [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)。](tag:hws_hk)
  --spec.hostNetwork.vpc
    required    string    body    **参数解释：**
    用于创建节点的VPC的ID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    - 方法2：通过虚拟私有云服务的API接口查询。
      [链接请参见[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html)。](tag:hws)
      [链接请参见[查询VPC列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_api01_0003.html)。](tag:hws_hk)
  --metadata.alias
    optional    string    body    集群显示名，用于在 CCE 界面显示，该名称创建后可修改。
    
    命名规则：以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围4-128位，且不能以中划线(-)结尾。
    
    显示名和其他集群的名称、显示名不可以重复。
    
    在创建集群、更新集群请求体中，集群显示名alias未指定或取值为空，表示与集群名称name一致。在查询集群等响应体中，集群显示名alias将必然返回，未配置时将返回集群名称name。
  --metadata.annotations.{*}
    optional    string    body    **参数解释：**
    集群注解，由key/value组成：
    
    ```
    "annotations": {
       "key1" : "value1",
       "key2" : "value2"
    }
    ```
    **约束限制：**
    该字段不会被数据库保存，当前仅用于指定集群待安装插件。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
    
    >    - Annotations不用于标识和选择对象。Annotations中的元数据可以是small或large，structured或unstructured，并且可以包括标签不允许使用的字符。
    >    - 可通过加入"cluster.install.addons.external/install": "[{\\"addonTemplateName\\":\\"icagent\\"}]"的键值对在创建集群时安装ICAgent。
  --metadata.creationTimestamp
    optional    string    body    **参数解释：**
    集群创建时间。
    **约束限制：**
    创建集群时自动记录，不支持传入。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --metadata.labels.{*}
    optional    string    body    集群标签，key/value对格式。
    
    >  该字段值由系统自动生成，用于升级时前端识别集群支持的特性开关，用户指定无效。
  --metadata.timezone
    optional    string    body    **参数解释：**
    集群时区。[IANA Time Zone Database](https://www.iana.org/time-zones)中收录的时区名称, 例如："Asia/Shanghai"。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --metadata.uid
    optional    string    body    集群ID，资源唯一标识，创建成功后自动生成，填写无效。在创建包周期集群时，响应体不返回集群ID。
  --metadata.updateTimestamp
    optional    string    body    **参数解释：**
    集群更新时间。
    **约束限制：**
    更新集群时自动记录，不支持传入。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.agencyName
    optional    string    body    **参数解释：**
    指定集群使用的委托。该委托用于生成集群中组件使用的临时访问凭证，在集群中自动创建其他相关云服务的资源时会使用该委托权限。当不传或为空时，集群将自动选择使用CCE的系统委托cce_admin_trust或cce_cluster_agency。
    
    [ > 关于CCE系统委托的说明详情参见[系统委托说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0556.html)](tag:hws)
    [ > 关于CCE系统委托的说明详情参见[系统委托说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0556.html)](tag:hws_hk)
    
    **约束限制：**
    仅1.27及以上版本集群支持该参数
    
    **取值范围：**
    不涉及
    **默认取值：**
    空
  --spec.authentication.authenticatingProxy.ca
    optional    string    body    authenticating_proxy模式配置的x509格式CA证书(base64编码)。当集群认证模式为authenticating_proxy时，此项必须填写。
    
    
    最大长度：1M
  --spec.authentication.authenticatingProxy.cert
    optional    string    body    authenticating_proxy模式配置的x509格式CA证书签发的客户端证书，用于kube-apiserver到扩展apiserver的认证。(base64编码)。当集群认证模式为authenticating_proxy时，此项必须填写。
  --spec.authentication.authenticatingProxy.privateKey
    optional    string    body    authenticating_proxy模式配置的x509格式CA证书签发的客户端证书时对应的私钥，用于kube-apiserver到扩展apiserver的认证。Kubernetes集群使用的私钥尚不支持密码加密，请使用未加密的私钥。(base64编码)。当集群认证模式为authenticating_proxy时，此项必须填写。
  --spec.authentication.mode
    optional    string    body    集群认证模式。
    - kubernetes 1.11及之前版本的集群支持“x509”、“rbac”和“authenticating_proxy”，默认取值为“x509”。
    - kubernetes 1.13及以上版本的集群支持“rbac”和“authenticating_proxy”，默认取值为“rbac”。
  --spec.az
    optional    string    body    **参数解释：**
    可用区（废弃中）。
    [CCE支持的可用区请参考[地区和终端节点](https://console.huaweicloud.com/apiexplorer/#/endpoint/CCE)。](tag:hws)
    
    [CCE支持的可用区请参考[地区和终端节点](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE)。](tag:hws_hk)
    **约束限制：**
    仅查询接口返回该字段。
  --spec.billingMode
    optional    integer    body    集群的计费方式。
    - 0: 按需计费
    [- 1: 包周期](tag:hws,hws_hk)
    
    默认为“按需计费”。
  --spec.category
    optional    string    body    集群类别：
    - CCE：CCE集群
      CCE集群支持虚拟机与裸金属服务器混合、GPU、NPU等异构节点的混合部署，基于高性能网络模型提供全方位、多场景、安全稳定的容器运行环境。
    [- Turbo: CCE Turbo集群。
      全面基于云原生基础设施构建的云原生2.0的容器引擎服务，具备软硬协同、网络无损、安全可靠、调度智能的优势，为用户提供一站式、高性价比的全新容器服务体验。](tag:hws,hws_hk,dt,hcs,g42,sbc)
  --spec.certificateAuthority.data
    optional    string    body    **参数解释：**
    Base64编码的CCE集群根证书
    **约束限制：**
    该字段仅在获取指定的集群时返回
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.clusterOps.alarm.alarmRuleTemplateId
    optional    string    body    **参数解释：**
    开启告警助手时传入告警模板ID。默认采用容器场景下的告警规则模板。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.clusterOps.alarm.promEnterpriseProjectID
    optional    string    body    **参数解释：**
    开启告警助手时传入AOM普罗实例的企业项目id。若未安装普罗插件或者未对接AOM实例，此参数无需指定，告警中心将不会创建指标类告警规则。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.clusterOps.alarm.promInstanceID
    optional    string    body    **参数解释：**
    开启告警助手时传入AOM普罗实例的id。若未安装普罗插件或者未对接AOM实例，此参数无需指定，告警中心将不会创建指标类告警规则。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.clusterOps.alarm.topics.[N]
    optional    array<string>    body    **参数解释：**
    联系组列表。填写SMN主题名称，通过配置告警联系组，分组管理订阅终端，接收告警信息。
    **约束限制：**
    不涉及
  --spec.clusterTags.[N].key
    optional    string    body    **参数解释：**
    Key值。
    **约束限制：**
    不涉及
    **取值范围：**
    - 不能为空且首尾不能包含空格，最多支持128个字符
    - 可用UTF-8格式表示的任意语种字母、数字和空格
    - 支持部分特殊字符：_.:=+-@
    - 不能以"\_sys\_"开头
    
    **默认取值：**
    不涉及
  --spec.clusterTags.[N].value
    optional    string    body    Value值。
    - 可以为空但不能缺省，最多支持255个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
  --spec.configurationsOverride.[N].configurations.[N].name
    optional    string    body    **参数解释：**
    组件配置参数名称。
    
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0652.html)。](tag:hws)
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0652.html)。](tag:hws_hk)
    **约束限制：**
    若指定了不支持的组件或组件不支持的参数，该配置项将被忽略。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.configurationsOverride.[N].configurations.[N].value
    optional    object    body    **参数解释：**
    组件配置参数值。
    
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0652.html)。](tag:hws)
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0652.html)。](tag:hws_hk)
    **约束限制：**
    若指定了不支持的组件或组件不支持的参数，该配置项将被忽略。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.configurationsOverride.[N].name
    optional    string    body    组件名称
  --spec.containerNetwork.cidr
    optional    string    body    容器网络网段，建议使用网段10.0.0.0/12~19，172.16.0.0/16~19，192.168.0.0/16~19，如存在网段冲突，将会报错。
    
    此参数在集群创建后不可更改，请谨慎选择。（已废弃，如填写cidrs将忽略该cidr）
  --spec.containerNetwork.cidrs.[N].cidr
    optional    string    body    容器网络网段，建议使用网段10.0.0.0/12~19，172.16.0.0/16~19，192.168.0.0/16~19。
  --spec.containerNetwork.enableContainerCIDRsReservation
    optional    boolean    body    **参数解释**：
    VPC容器网段预留。在VPC的默认路由表中添加容器网段路由，避免创建与容器网段冲突的子网。支持的集群版本如下：
    - v1.28.15-r70及以上版本
    - v1.29.15-r30及以上版本
    - v1.30.14-r30及以上版本
    - v1.31.10-r30及以上版本
    - v1.32.6-r30及以上版本
    - v1.33.5-r20及以上版本
    
    **约束限制**：
    仅支持VPC网络模型集群。不支持集群设置不生效。
    **取值范围**：
    - false：不开启VPC容器网段预留
    - true：开启VPC容器网段预留
    
    **默认取值**：
    false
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
    optional    boolean    body    集群删除保护，默认为false关闭，如果开启后用户将无法删除该集群。
  --spec.description
    optional    string    body    **参数解释：**
    集群描述，对于集群使用目的的描述，可根据实际情况自定义，默认为空。集群创建成功后可通过接口[更新指定的集群](cce_02_0240.xml)来做出修改，也可在CCE控制台中对应集群的“集群详情”下的“描述”处进行修改。
    **约束限制：**
    仅支持utf-8编码，长度必须小于等于200个字节
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.enableAutoResizing
    optional    boolean    body    **参数解释：**
    是否启用CCE Standard/Turbo集群自动升配功能。
    **约束限制：**
    当前集群自动升配功能受限开放。
    集群支持范围：
    - 版本范围：v1.27及以上
    - 规格范围：cce.s2.*规格的集群支持启用自动升配
    
    **取值范围：**
    - true: 启用自动升配能力
    - false: 禁用自动升配能力
    
    **默认取值：**
    默认false
  --spec.enableAutopilot
    optional    boolean    body    **参数解释：**
    是否为Autopilot集群。
    **约束限制：**
    不涉及
    **取值范围：**
    - true: 创建Autopilot类型集群
    - false: 创建CCE/Turbo类型集群
    
    **默认取值：**
    默认false
  --spec.enableDistMgt
    optional    boolean    body    集群开启对分布式云支持。创建CCE Turbo集群时，可在创建集群过程中，开启对分布式云(cloudpond)支持。
  --spec.enableMasterVolumeEncryption
    optional    boolean    body    集群控制节点系统盘、数据盘加密。默认使用AES_256加密算法。CCE、Turbo集群1.25及以上版本开始支持。集群创建后不支持修改。开启后存在一定的磁盘读写性能损耗。
  --spec.encryptionConfig.kmsKeyID
    optional    string    body    **参数解释**：
    kms密钥ID
    - 集群创建API中，如果mode字段设置为Default，无需填写该字段；如果mode字段设置为KMS，则支持填写该字段。若字段为空，则默认使用KMS默认密钥进行填充，默认密钥不存在时云服务将自动为用户创建cce/default默认密钥。 用户需使用真实存在的KMS密钥，并且在集群生命周期结束前，禁止删除、禁用密钥等操作，防止集群功能异常（集群设置该密钥后不允许修改）。 
    - 集群查询API中，如果mode字段设置为Default，则该字段返回为空；若mode字段设置为KMS，则该字段为具体的密钥ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.encryptionConfig.mode
    optional    string    body    **参数解释**：
    加密模式，取值为Default或KMS。默认为Default，即使用cce本地密钥加密。若使用KMS加密模式则使用用户自定义密钥或默认密钥加密secret资源。 若用户在创建时未填写，则集群查询接口中默认会返回Default。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围：[Default, KMS];
    **默认取值**：
    Default
  --spec.eniNetwork.eniSubnetCIDR
    optional    string    body    ENI子网CIDR(废弃中)
  --spec.eniNetwork.eniSubnetId
    optional    string    body    **参数解释：**
    ENI所在子网的IPv4子网ID。
    **约束限制：**
    暂不支持IPv6。该字段将会被废弃，推荐使用新字段subnets。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
    
    获取方法如下：
    
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找IPv4子网ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询，获取响应中neutron_subnet_id字段的值。
      [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。](tag:hws)
      [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)。](tag:hws_hk)
  --spec.eniNetwork.subnets.[N].subnetID
    optional    string    body    **参数解释：**
    用于创建容器网卡的子网的IPv4子网ID。
    **约束限制：**
    暂不支持IPv6
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
    
    获取方法如下：
    
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找IPv4子网ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询，获取响应中neutron_subnet_id字段的值。
    [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。](tag:hws)
    [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)。](tag:hws_hk)
  --spec.extendParam.alpha.cce/fixPoolMask
    optional    string    body    容器网络固定IP池掩码位数，仅vpc-router网络支持。
    
    该参数决定节点可分配容器IP数量，与创建节点时设置的maxPods参数共同决定节点最多可以创建多少个Pod，
    具体请参见[节点最多可以创建多少Pod](maxPods.xml)。
    
     整数字符传取值范围: 24 ~ 28
  --spec.extendParam.clusterAZ
    optional    string    body    集群控制节点可用区配置。
    
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/endpoint?CCE)](tag:hws)
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/intl/zh-cn/endpoint?CCE)](tag:hws_hk)
      
    - multi_az：多可用区，可选。仅使用高可用集群时才可以配置多可用区。
    - 专属云计算池可用区：用于指定专属云可用区部署集群控制节点。如果需配置专属CCE集群，该字段为必选。
  --spec.extendParam.clusterExternalIP
    optional    string    body    **参数解释：**
    集群控制节点弹性公网IP，绑定后可以通过该弹性公网IP访问集群管控面API。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.extendParam.decMasterFlavor
    optional    string    body    专属CCE集群指定可控制节点的规格。
  --spec.extendParam.dockerUmaskMode
    optional    string    body    集群默认Docker的UmaskMode配置，可取值为secure或normal，不指定时默认为normal。
  --spec.extendParam.dssMasterVolumes
    optional    string    body    用于指定控制节点的系统盘和数据盘使用专属分布式存储，未指定或者值为空时，默认使用EVS云硬盘。
    
    如果配置专属CCE集群，该字段为必选，请按照如下格式设置：
    
    ```
    <rootVol.dssPoolID>.<rootVol.volType>;<dataVol.dssPoolID>.<dataVol.volType>
    ```
    
    字段说明：
    - rootVol为系统盘；dataVol为数据盘；
    - dssPoolID为专属分布式存储池ID；
    - volType为专属分布式存储池的存储类型，如SAS、SSD。
    
    样例：c950ee97-587c-4f24-8a74-3367e3da570f.sas;6edbc2f4-1507-44f8-ac0d-eed1d2608d38.ssd
    
    > 非专属CCE集群不支持配置该字段。
  --spec.extendParam.enterpriseProjectId
    optional    string    body    集群所属的企业项目ID。
    >   - 需要开通企业项目功能后才可配置企业项目。
    >   - 集群所属的企业项目与集群下所关联的其他云服务资源所属的企业项目必须保持一致。
  --spec.extendParam.isAutoPay
    optional    string    body    是否自动扣款
    - “true”：自动扣款
    - “false”：不自动扣款
    > billingMode为1时生效，不填写此参数时默认不会自动扣款。
  --spec.extendParam.isAutoRenew
    optional    string    body    是否自动续订
    - “true”：自动续订
    - “false”：不自动续订
    > billingMode为1时生效，不填写此参数时默认不会自动续费。
  --spec.extendParam.kubeProxyMode
    optional    string    body    服务转发模式，支持以下三种实现：
    
    - nftables：仅1.35集群及以上版本支持。替代iptables的新一代转发模式，规则管理高效、性能更优，原生支持IPv6，适配各类Service规模与集群场景，兼顾高并发短链接与大规模集群需求。
    - iptables：社区传统的kube-proxy模式，完全以iptables规则的方式来实现service负载均衡。该方式最主要的问题是在服务多的时候产生太多的iptables规则，非增量式更新会引入一定的时延，大规模情况下有明显的性能问题
    - ipvs：主导开发并在社区获得广泛支持的kube-proxy模式，采用增量式更新，吞吐更高，速度更快，并可以保证service更新期间连接保持不断开，适用于大规模场景。
    
    > 此参数已废弃，若同时指定此参数和ClusterSpec下的kubeProxyMode，以ClusterSpec下的为准。
  --spec.extendParam.kubernetes.io/cpuManagerPolicy
    optional    string    body    集群CPU管理策略。取值为none（或空值）或static，默认为none（或空值）。
    - none(或空值)：关闭工作负载实例独占CPU核的功能，优点是CPU共享池的可分配核数较多
    - static：支持给节点上的工作负载实例配置CPU独占，适用于对CPU缓存和调度延迟敏感的工作负载[，Turbo集群下仅对普通容器节点有效，安全容器节点无效](tag:hws,hws_hk,dt,g42,sbc)。
  --spec.extendParam.orderID
    optional    string    body    订单ID，集群付费类型为自动付费包周期类型时，响应中会返回此字段(仅创建场景涉及)。
  --spec.extendParam.periodNum
    optional    integer    body    订购周期数，取值范围：
    - periodType=month（周期类型为月）时，取值为[1-9]。
    - periodType=year（周期类型为年）时，取值为1-3。
    > 作为请求参数，billingMode为1时生效，且为必选。
    > 作为响应参数，仅在创建包周期集群时返回。
  --spec.extendParam.periodType
    optional    string    body    - month：月
    - year：年
    > 作为请求参数，billingMode为1（包周期）时生效，且为必选。
    > 作为响应参数，仅在创建包周期集群时返回。
  --spec.extendParam.upgradefrom
    optional    string    body    **参数解释：**
    记录集群通过何种升级方式升级到当前版本。
    **约束限制：**
    仅查询接口返回该字段
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.flavor
    optional    string    body    **参数解释：**
    集群规格，当集群为v1.15及以上版本时支持创建后变更，详情请参见[变更集群规格](ResizeCluster.xml)。请按实际业务需求进行选择
    **约束限制：**
    不涉及
    **取值范围：**
    - cce.s1.small: 小规模单控制节点CCE集群（最大50节点）
    - cce.s1.medium: 中等规模单控制节点CCE集群（最大200节点）
    - cce.s1.large: 大规模单控制节点CCE集群（最大1000节点）
    - cce.s2.small: 小规模三控制节点CCE集群（最大50节点）
    - cce.s2.medium: 中等规模三控制节点CCE集群（最大200节点）
    - cce.s2.large: 大规模三控制节点CCE集群（最大1000节点）
    - cce.s2.xlarge: 超大规模三控制节点CCE集群（最大2000节点）
    [- cce.s3.small: 小规模五控制节点CCE集群（最大50节点）](tag:hcs,hcs_sm)
    [- cce.s3.medium: 中等规模五控制节点CCE集群（最大200节点）](tag:hcs,hcs_sm)
    [- cce.s3.large: 大规模五控制节点CCE集群（最大1000节点）](tag:hcs,hcs_sm)
    [- cce.s3.xlarge: 超大规模五控制节点CCE集群（最大2000节点）](tag:hcs,hcs_sm)
    
    [专属云特殊规格如下：](tag:hws,hws_hk,hcs,hcs_sm)
    [- cce.dec.s1.small: 小规模单控制节点的专属云CCE集群（最大50节点）](tag:hws,hws_hk)
    [- cce.dec.s1.medium: 中等规模单控制节点的专属云CCE集群（最大200节点）](tag:hws,hws_hk)
    [- cce.dec.s1.large: 大规模单控制节点的专属云CCE集群（最大1000节点）](tag:hws,hws_hk)
    [- cce.dec.s1.xlarge: 超大规模单控制节点的专属云CCE集群（最大2000节点）](tag:hws,hws_hk)
    [- cce.dec.s2.small: 小规模三控制节点的专属云CCE集群（最大50节点）](tag:hws,hws_hk)
    [- cce.dec.s2.medium: 中等规模三控制节点的专属云CCE集群（最大200节点）](tag:hws,hws_hk)
    [- cce.dec.s2.large: 大规模三控制节点的专属云CCE集群（最大1000节点）](tag:hws,hws_hk)
    [- cce.dec.s2.xlarge: 超大规模三控制节点的专属云CCE集群（最大2000节点）](tag:hws,hws_hk)
    [- cce.dec.s3.small: 小规模五控制节点的专属云CCE集群（最大50节点）](tag:hcs,hcs_sm)
    [- cce.dec.s3.medium: 中等规模五控制节点的专属云CCE集群（最大200节点）](tag:hcs,hcs_sm)
    [- cce.dec.s3.large: 大规模五控制节点的专属云CCE集群（最大1000节点）](tag:hcs,hcs_sm)
    [- cce.dec.s3.xlarge: 超大规模五控制节点的专属云CCE集群（最大2000节点）](tag:hcs,hcs_sm)
    
    **默认取值：**
    cce.s1.small
    [专属云场景默认为cce.dec.s1.small](tag:hws,hws_hk,hcs,hcs_sm)
    
    >    关于规格参数中的字段说明如下：
    >    - s1：单控制节点的集群，控制节点数为1。单控制节点故障后，集群将不可用，但已运行工作负载不受影响。
    >    - s2：三控制节点的集群，即高可用集群，控制节点数为3。当某个控制节点故障时，集群仍然可用。
    [>   - s3：五控制节点的集群，即超高可用集群，控制节点数为5。当某2个控制节点故障时，集群仍然可用。](tag:hcs,hcs_sm)
    [>   - dec：表示专属云的CCE集群规格。例如cce.dec.s1.small表示小规模单控制节点的专属云CCE集群（最大50节点）。](tag:hws,hws_hk)
    >    - small：表示集群支持管理的最大节点规模为50节点。
    >    - medium：表示集群支持管理的最大节点规模为200节点。
    >    - large：表示集群支持管理的最大节点规模为1000节点。
    >    - xlarge：表示集群支持管理的最大节点规模为2000节点。
  --spec.hostNetwork.SecurityGroup
    optional    string    body    集群默认的Node节点安全组ID，不指定该字段系统将自动为用户创建默认Node节点安全组，指定该字段时集群将绑定指定的安全组。Node节点安全组需要放通部分端口来保证正常通信。[详细设置请参考[集群安全组规则配置](https://support.huaweicloud.com/cce_faq/cce_faq_00265.html)。](tag:hws)[详细设置请参考[集群安全组规则配置](https://support.huaweicloud.com/intl/zh-cn/cce_faq/cce_faq_00265.html)。](tag:hws_hk)
  --spec.hostNetwork.autoGenerateSecurityGroupHardeningConfig.portsToDisable.[N]
    optional    array<string>    body    **参数解释：**
    自动创建安全组时可选择不开放node节点相关端口，支持单端口和端口段两种形式。示例如下：
    ```
    "portsToDisable": ["22", "4090-4099"]
    ```
    **约束限制：**
    若指定了节点安全组SecurityGroup，该配置项将被忽略。
    只针对CCE Standard和Turbo集群的node安全组生效，不支持master安全组，不支持eni安全组。
    **取值范围：**
    端口号仅支持整数，范围[1-65535]
    **默认取值：**
    不涉及
  --spec.hostNetwork.controlPlaneSecurityGroup
    optional    string    body    **参数解释：**
    集群控制面节点安全组ID。
    **约束限制：**
    创建成功后自动生成，填写无效。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.ipv6enable
    optional    boolean    body    集群是否使用IPv6模式，1.15版本及以上支持。
  --spec.kubeProxyMode
    optional    string    body    服务转发模式，支持以下三种实现：
    
    - nftables：仅1.35集群及以上版本支持。替代iptables的新一代转发模式，规则管理高效、性能更优，原生支持IPv6，适配各类Service规模与集群场景，兼顾高并发短链接与大规模集群需求。
    - iptables：社区传统的kube-proxy模式，完全以iptables规则的方式来实现service负载均衡。该方式最主要的问题是在服务多的时候产生太多的iptables规则，非增量式更新会引入一定的时延，大规模情况下有明显的性能问题。
    - ipvs：主导开发并在社区获得广泛支持的kube-proxy模式，采用增量式更新，吞吐更高，速度更快，并可以保证service更新期间连接保持不断开，适用于大规模场景。
    
    > 1.35及以上版本默认使用nftables转发模式，1.35以下版本默认使用iptables转发模式。
  --spec.kubernetesSvcIpRange
    optional    string    body    服务网段参数，kubernetes clusterIP取值范围，1.11.7版本及以上支持。创建集群时如若未传参，默认为"10.247.0.0/16"。该参数废弃中，推荐使用新字段serviceNetwork，包含IPv4服务网段。
  --spec.legacyVersion
    optional    string    body    **参数解释：**
    CCE集群旧版本（已废弃），无实际功能，仅用于集群version与platformVersion组合展示，该版本号全局内唯一。如集群version为va.b, platformVersion为cce.X.Y，则legacyVersion值为va.b.X-rY。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.masters.[N].availabilityZone
    optional    string    body    **参数解释：**
    控制节点所在的可用区，需要指定可用区（AZ）的名称。
    [CCE支持的可用区请参考[地区和终端节点](https://console.huaweicloud.com/apiexplorer/#/endpoint/CCE)](tag:hws)
    [CCE支持的可用区请参考[地区和终端节点](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE)](tag:hws_hk)
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.masters.[N].faultDomain
    optional    string    body    故障域。
    1. 指定该字段需要当前系统已开启故障域特性，否则校验失败。
    2. 仅单az场景支持且必须显式指定az。
  --spec.masters.[N].flavor
    optional    string    body    规格
  --spec.offloadCluster
    optional    boolean    body    CCE Turbo集群
  --spec.platformVersion
    optional    string    body    CCE集群平台版本号，表示集群版本(version)下的内部版本。用于跟踪某一集群版本内的迭代，集群版本内唯一，跨集群版本重新计数。不支持用户指定，集群创建时自动选择对应集群版本的最新平台版本。
    
    platformVersion格式为：cce.X.Y
    - X: 表示内部特性版本。集群版本中特性或者补丁修复，或者OS支持等变更场景。其值从1开始单调递增。
    - Y: 表示内部特性版本的补丁版本。仅用于特性版本上线后的软件包更新，不涉及其他修改。其值从0开始单调递增。
  --spec.publicAccess.cidrs.[N]
    optional    array<string>    body    白名单网段。
  --spec.secretConfig.disableDefaultAddonCredSecret
    optional    boolean    body    **参数解释：**
    是否在集群中禁用默认插件凭证（paas.elb、paas.aksk secret）。该Secret的data内容是临时AK/SK数据，部分插件在未配置自定义委托时会使用它作为IAM凭证访问其他云服务。
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/usermanual-cce/cce_10_1111.html)。](tag:hws)
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_1111.html)。](tag:hws_hk)
    **约束限制：**
    仅当集群中所有需要访问云服务的插件均已配置自定义委托后，才能禁用该Secret。
    **取值范围：**
    - true: 禁用
    - false: 启用
    
    **默认取值：**
    新建集群默认true
  --spec.secretConfig.disableDefaultImagePullSecret
    optional    boolean    body    **参数解释：**
    是否在集群中禁用默认镜像访问凭证（default-secret secret）。该Secret的data内容是SWR临时登录指令，用于SWR的私有镜像拉取。
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/usermanual-cce/cce_10_1111.html)。](tag:hws)
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_1111.html)。](tag:hws_hk)
    **约束限制：**
    需确保集群中的工作负载不使用default-secret作为镜像拉取凭证（配置了镜像免密下载或者使用自定义镜像拉取凭证），否则禁用该Secret后可能会导致镜像拉取失败。
    **取值范围：**
    - true: 禁用
    - false: 启用
    
    **默认取值：**
    false
  --spec.secretConfig.disableNodeAgencyCredSecret
    optional    boolean    body    **参数解释：**
    是否在集群中禁用节点凭证（node-agency-cred secret）。该Secret的data内容是临时AK/SK数据，节点上安装的系统组件默认使用该凭证。
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/usermanual-cce/cce_10_1111.html)。](tag:hws)
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_1111.html)。](tag:hws_hk)
    **约束限制：**
    需确保已为每个节点/节点池配置委托，且委托至少具备cce:node:get、cce::assumeAgencyForPodIdentity权限，否则禁用该Secret会导致节点安装、运行异常。
    **取值范围：**
    - true: 禁用
    - false: 启用
    
    **默认取值：**
    false
  --spec.serviceNetwork.IPv4CIDR
    optional    string    body    **参数解释：**
    kubernetes clusterIP IPv4 CIDR取值范围。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    默认为"10.247.0.0/16"。
  --spec.serviceNetwork.IPv6CIDR
    optional    string    body    **参数解释：**
    kubernetes clusterIP IPv6 CIDR取值范围。
    **约束限制：**
    仅开启IPV6双栈的Turbo集群支持配置IPv6服务网段。
    **取值范围：**
    不涉及
    **默认取值：**
    Turbo集群默认为"fc00::/112"
    CCE集群默认为"fd00:1234::/120"
  --spec.supportIstio
    optional    boolean    body    支持Istio
  --spec.type
    optional    string    body    **参数解释：**
    集群Master节点架构
    **约束限制：**
    不涉及
    **取值范围：**
    - VirtualMachine：Master节点为x86架构服务器
    - [ARM64: Master节点为鲲鹏（ARM架构）服务器](tag:hws,hws_hk,hcs)
    
    **默认取值：**
    VirtualMachine[，如若VirtualMachine资源不足，取值为ARM64](tag:hws,hws_hk,hcs)
  --spec.version
    optional    string    body    **参数解释：**
    集群版本，与Kubernetes社区基线版本保持一致，建议选择最新商用版本。
    [> 关于Kubernetes版本策略，请参见[Kubernetes版本策略](https://support.huaweicloud.com/bulletin-cce/cce_bulletin_0033.html)](tag:hws)
    [> 关于Kubernetes版本策略，请参见[Kubernetes版本策略](https://support.huaweicloud.com/intl/zh-cn/bulletin-cce/cce_bulletin_0033.html)](tag:hws_hk)
    
    在CCE控制台支持创建三种最新版本的集群。可登录CCE控制台创建集群，在“版本”处获取到集群版本。
    其它集群版本，当前仍可通过api创建，但后续会逐渐下线，具体下线策略请关注CCE官方公告。
    **约束限制：**
    格式必须为：vX.Y[.Z[-rN]]，例如 v1.30，v1.30.0，v1.30.0-r0 都将创建1.30版本的集群
    - X: 对应社区Kubernetes的主要版本
    - Y: 对应社区Kubernetes的次要版本
    - Z: 对应社区Kubernetes的补丁版本
    [- N: 对应CCE补丁版本，关于CCE补丁版本详情，请参见[补丁版本发布记录](https://support.huaweicloud.com/bulletin-cce/cce_10_0405.html)](tag:hws)
    [- N: 对应CCE补丁版本，关于CCE补丁版本详情，请参见[补丁版本发布记录](https://support.huaweicloud.com/intl/zh-cn/bulletin-cce/cce_10_0405.html)](tag:hws_hk)
    
    **取值范围：**
    不涉及
    **默认取值：**
    - 若不配置，默认创建最新版本的集群。
    - 若指定集群基线版本但是不指定具体r版本，则系统默认选择对应集群版本的最新r版本。建议不指定具体r版本由系统选择最新版本。
    
    [>    - Turbo集群支持1.19及以上版本商用。](tag:hws,hws_hk,dt)
    [>    - Turbo集群支持1.23及以上版本商用。](tag:hcs,g42,sbc)
  --status.conditions.[N].lastProbeTime
    optional    string    body    **参数解释**：
    上次状态检查时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --status.conditions.[N].lastTransitTime
    optional    string    body    **参数解释**：
    上次状态变更时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --status.conditions.[N].message
    optional    string    body    **参数解释**：
    Condition详细描述。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --status.conditions.[N].reason
    optional    string    body    **参数解释**：
    上次状态变更原因。
    **约束限制**：
    不涉及
    **取值范围**：
    - type为ClusterCertificate、ClusterCustomCertificate时取值范围：
      - CertificateValid：证书状态正常
      - CertificateExpiringWithin180Days：证书有效期低于180天
      - CertificateExpiringWithin30Days：证书有效期低于30天
      - CertificateExpired：证书已过期
    - type为CertificateRotation、CustomCertificateRotation时取值范围：
      - RotationInProgress：更新中
      - RotationSucceeded：更新成功
      - RotationFailed：更新失败
    
    **默认取值**：
    不涉及
  --status.conditions.[N].status
    optional    string    body    **参数解释**：
    Condition当前状态。
    **约束限制**：
    不涉及
    **取值范围**：
    - "True"
    - "False"
    
    **默认取值**：
    不涉及
  --status.conditions.[N].type
    optional    string    body    **参数解释**：
    状态类型。
    **约束限制**：
    不涉及
    **取值范围**：
    - "AgencyAvailable": CCE集群自定义委托的状态。
    - "ClusterCertificate": CCE集群证书的状态。
    - "ClusterCustomCertificate": CCE集群自有证书的状态。
    - "CertificateRotation": CCE集群证书更新的状态。
    - "CustomCertificateRotation": CCE集群自有证书更新的状态。
    - "OpenIDConnectProcessing": CCE集群开启OIDC特性处理中状态。
    - "OpenIDConnectProcessSuccess": CCE集群开启OIDC特性成功状态。
    - "OpenIDConnectProcessFailed": CCE集群开启OIDC特性失败状态。
    
    **默认取值**：
    不涉及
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
    optional    string    body    **参数解释：**
    任务ID，集群当前状态关联的任务ID。当前支持:
    - 创建集群时返回关联的任务ID，可通过任务ID查询创建集群的附属任务信息；
    - 删除集群或者删除集群失败时返回关联的任务ID，此字段非空时，可通过任务ID查询删除集群的附属任务信息。
    
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    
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
    - ScalingUp：扩容中，表示集群正处于扩容过程中。
    - ScalingDown：缩容中，表示集群正处于缩容过程中。
    - Creating：创建中，表示集群正处于创建过程中。
    - Deleting：删除中，表示集群正处于删除过程中。
    - Upgrading：升级中，表示集群正处于升级过程中。
    - Resizing：规格变更中，表示集群正处于变更规格中。
    - RollingBack：回滚中，表示集群正处于回滚过程中。
    - RollbackFailed：回滚异常，表示集群回滚异常。
    - Hibernating：休眠中，表示集群正处于休眠过程中。
    - Hibernation：已休眠，表示集群正处于休眠状态。
    - Awaking：唤醒中，表示集群正处于从休眠状态唤醒的过程中。
    - Empty：集群无任何资源（已废弃）
    - Error：错误，表示集群资源异常，可尝试手动删除。
  --status.reason
    optional    string    body    集群变为当前状态的原因，在集群在非“Available”状态下时，会返回此参数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCE CreateCluster/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreateCluster/v3 --skeleton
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
      "timezone": "string",
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "agencyName": "string",
      "authentication": {
        "authenticatingProxy": {
          "ca": "string",
          "cert": "string",
          "privateKey": "string"
        },
        "mode": "string"
      },
      "az": "string",
      "billingMode": 0,
      "category": "CCE",
      "certificateAuthority": {
        "data": "string"
      },
      "clusterOps": {
        "alarm": {
          "alarmRuleTemplateId": "string",
          "promEnterpriseProjectID": "string",
          "promInstanceID": "string",
          "topics": [
            {}
          ]
        }
      },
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
        "cidr": "string",
        "cidrs": [
          {
            "cidr": "string"
          }
        ],
        "enableContainerCIDRsReservation": true,
        "mode": "overlay_l2"
      },
      "customSan": [
        {}
      ],
      "deletionProtection": true,
      "description": "string",
      "enableAutoResizing": true,
      "enableAutopilot": true,
      "enableDistMgt": true,
      "enableMasterVolumeEncryption": true,
      "encryptionConfig": {
        "kmsKeyID": "c8e90454-62ed-4588-b1c1-bbb6d405fb71",
        "mode": "KMS"
      },
      "eniNetwork": {
        "eniSubnetCIDR": "string",
        "eniSubnetId": "string",
        "subnets": [
          {
            "subnetID": "string"
          }
        ]
      },
      "extendParam": {
        "alpha": {
          "cce/fixPoolMask": "string"
        },
        "clusterAZ": "string",
        "clusterExternalIP": "string",
        "decMasterFlavor": "string",
        "dockerUmaskMode": "string",
        "dssMasterVolumes": "string",
        "enterpriseProjectId": "string",
        "isAutoPay": "string",
        "isAutoRenew": "string",
        "kubeProxyMode": "string",
        "kubernetes": {
          "io/cpuManagerPolicy": "string"
        },
        "orderID": "string",
        "periodNum": 0,
        "periodType": "string",
        "upgradefrom": "string"
      },
      "flavor": "string",
      "hostNetwork": {
        "SecurityGroup": "string",
        "autoGenerateSecurityGroupHardeningConfig": {
          "portsToDisable": [
            {}
          ]
        },
        "controlPlaneSecurityGroup": "string",
        "subnet": "string",
        "vpc": "string"
      },
      "ipv6enable": true,
      "kubeProxyMode": "nftables",
      "kubernetesSvcIpRange": "string",
      "legacyVersion": "string",
      "masters": [
        {
          "availabilityZone": "string",
          "faultDomain": "FD1",
          "flavor": "string"
        }
      ],
      "offloadCluster": true,
      "platformVersion": "string",
      "publicAccess": {
        "cidrs": [
          {}
        ]
      },
      "secretConfig": {
        "disableDefaultAddonCredSecret": true,
        "disableDefaultImagePullSecret": true,
        "disableNodeAgencyCredSecret": true
      },
      "serviceNetwork": {
        "IPv4CIDR": "string",
        "IPv6CIDR": "string"
      },
      "supportIstio": true,
      "type": "VirtualMachine",
      "version": "string"
    },
    "status": {
      "conditions": [
        {
          "lastProbeTime": "string",
          "lastTransitTime": "string",
          "message": "string",
          "reason": "string",
          "status": "string",
          "type": "AgencyAvailable"
        }
      ],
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
hcloud CCE CreateCluster/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    **参数解释：**
    集群注解，由key/value组成：
    
    ```
    "annotations": {
       "key1" : "value1",
       "key2" : "value2"
    }
    ```
    **约束限制：**
    该字段不会被数据库保存，当前仅用于指定集群待安装插件。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
    
    >    - Annotations不用于标识和选择对象。Annotations中的元数据可以是small或large，structured或unstructured，并且可以包括标签不允许使用的字符。
    >    - 可通过加入"cluster.install.addons.external/install": "[{\\"addonTemplateName\\":\\"icagent\\"}]"的键值对在创建集群时安装ICAgent。
  metadata.labels.{*}
    string    集群标签，key/value对格式。
    
    >  该字段值由系统自动生成，用于升级时前端识别集群支持的特性开关，用户指定无效。
  metadata.creationTimestamp
    string    **参数解释：**
    集群创建时间。
    **约束限制：**
    创建集群时自动记录，不支持传入。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.updateTimestamp
    string    **参数解释：**
    集群更新时间。
    **约束限制：**
    更新集群时自动记录，不支持传入。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  metadata.timezone
    string    **参数解释：**
    集群时区。[IANA Time Zone Database](https://www.iana.org/time-zones)中收录的时区名称, 例如："Asia/Shanghai"。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.category
    string    集群类别：
    - CCE：CCE集群
      CCE集群支持虚拟机与裸金属服务器混合、GPU、NPU等异构节点的混合部署，基于高性能网络模型提供全方位、多场景、安全稳定的容器运行环境。
    [- Turbo: CCE Turbo集群。
      全面基于云原生基础设施构建的云原生2.0的容器引擎服务，具备软硬协同、网络无损、安全可靠、调度智能的优势，为用户提供一站式、高性价比的全新容器服务体验。](tag:hws,hws_hk,dt,hcs,g42,sbc)
  spec.agencyName
    string    **参数解释：**
    指定集群使用的委托。该委托用于生成集群中组件使用的临时访问凭证，在集群中自动创建其他相关云服务的资源时会使用该委托权限。当不传或为空时，集群将自动选择使用CCE的系统委托cce_admin_trust或cce_cluster_agency。
    
    [ > 关于CCE系统委托的说明详情参见[系统委托说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0556.html)](tag:hws)
    [ > 关于CCE系统委托的说明详情参见[系统委托说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0556.html)](tag:hws_hk)
    
    **约束限制：**
    仅1.27及以上版本集群支持该参数
    
    **取值范围：**
    不涉及
    **默认取值：**
    空
  spec.type
    string    **参数解释：**
    集群Master节点架构
    **约束限制：**
    不涉及
    **取值范围：**
    - VirtualMachine：Master节点为x86架构服务器
    - [ARM64: Master节点为鲲鹏（ARM架构）服务器](tag:hws,hws_hk,hcs)
    
    **默认取值：**
    VirtualMachine[，如若VirtualMachine资源不足，取值为ARM64](tag:hws,hws_hk,hcs)
  spec.flavor
    string    **参数解释：**
    集群规格，当集群为v1.15及以上版本时支持创建后变更，详情请参见[变更集群规格](ResizeCluster.xml)。请按实际业务需求进行选择
    **约束限制：**
    不涉及
    **取值范围：**
    - cce.s1.small: 小规模单控制节点CCE集群（最大50节点）
    - cce.s1.medium: 中等规模单控制节点CCE集群（最大200节点）
    - cce.s1.large: 大规模单控制节点CCE集群（最大1000节点）
    - cce.s2.small: 小规模三控制节点CCE集群（最大50节点）
    - cce.s2.medium: 中等规模三控制节点CCE集群（最大200节点）
    - cce.s2.large: 大规模三控制节点CCE集群（最大1000节点）
    - cce.s2.xlarge: 超大规模三控制节点CCE集群（最大2000节点）
    [- cce.s3.small: 小规模五控制节点CCE集群（最大50节点）](tag:hcs,hcs_sm)
    [- cce.s3.medium: 中等规模五控制节点CCE集群（最大200节点）](tag:hcs,hcs_sm)
    [- cce.s3.large: 大规模五控制节点CCE集群（最大1000节点）](tag:hcs,hcs_sm)
    [- cce.s3.xlarge: 超大规模五控制节点CCE集群（最大2000节点）](tag:hcs,hcs_sm)
    
    [专属云特殊规格如下：](tag:hws,hws_hk,hcs,hcs_sm)
    [- cce.dec.s1.small: 小规模单控制节点的专属云CCE集群（最大50节点）](tag:hws,hws_hk)
    [- cce.dec.s1.medium: 中等规模单控制节点的专属云CCE集群（最大200节点）](tag:hws,hws_hk)
    [- cce.dec.s1.large: 大规模单控制节点的专属云CCE集群（最大1000节点）](tag:hws,hws_hk)
    [- cce.dec.s1.xlarge: 超大规模单控制节点的专属云CCE集群（最大2000节点）](tag:hws,hws_hk)
    [- cce.dec.s2.small: 小规模三控制节点的专属云CCE集群（最大50节点）](tag:hws,hws_hk)
    [- cce.dec.s2.medium: 中等规模三控制节点的专属云CCE集群（最大200节点）](tag:hws,hws_hk)
    [- cce.dec.s2.large: 大规模三控制节点的专属云CCE集群（最大1000节点）](tag:hws,hws_hk)
    [- cce.dec.s2.xlarge: 超大规模三控制节点的专属云CCE集群（最大2000节点）](tag:hws,hws_hk)
    [- cce.dec.s3.small: 小规模五控制节点的专属云CCE集群（最大50节点）](tag:hcs,hcs_sm)
    [- cce.dec.s3.medium: 中等规模五控制节点的专属云CCE集群（最大200节点）](tag:hcs,hcs_sm)
    [- cce.dec.s3.large: 大规模五控制节点的专属云CCE集群（最大1000节点）](tag:hcs,hcs_sm)
    [- cce.dec.s3.xlarge: 超大规模五控制节点的专属云CCE集群（最大2000节点）](tag:hcs,hcs_sm)
    
    **默认取值：**
    cce.s1.small
    [专属云场景默认为cce.dec.s1.small](tag:hws,hws_hk,hcs,hcs_sm)
    
    >    关于规格参数中的字段说明如下：
    >    - s1：单控制节点的集群，控制节点数为1。单控制节点故障后，集群将不可用，但已运行工作负载不受影响。
    >    - s2：三控制节点的集群，即高可用集群，控制节点数为3。当某个控制节点故障时，集群仍然可用。
    [>   - s3：五控制节点的集群，即超高可用集群，控制节点数为5。当某2个控制节点故障时，集群仍然可用。](tag:hcs,hcs_sm)
    [>   - dec：表示专属云的CCE集群规格。例如cce.dec.s1.small表示小规模单控制节点的专属云CCE集群（最大50节点）。](tag:hws,hws_hk)
    >    - small：表示集群支持管理的最大节点规模为50节点。
    >    - medium：表示集群支持管理的最大节点规模为200节点。
    >    - large：表示集群支持管理的最大节点规模为1000节点。
    >    - xlarge：表示集群支持管理的最大节点规模为2000节点。
  spec.version
    string    **参数解释：**
    集群版本，与Kubernetes社区基线版本保持一致，建议选择最新商用版本。
    [> 关于Kubernetes版本策略，请参见[Kubernetes版本策略](https://support.huaweicloud.com/bulletin-cce/cce_bulletin_0033.html)](tag:hws)
    [> 关于Kubernetes版本策略，请参见[Kubernetes版本策略](https://support.huaweicloud.com/intl/zh-cn/bulletin-cce/cce_bulletin_0033.html)](tag:hws_hk)
    
    在CCE控制台支持创建三种最新版本的集群。可登录CCE控制台创建集群，在“版本”处获取到集群版本。
    其它集群版本，当前仍可通过api创建，但后续会逐渐下线，具体下线策略请关注CCE官方公告。
    **约束限制：**
    格式必须为：vX.Y[.Z[-rN]]，例如 v1.30，v1.30.0，v1.30.0-r0 都将创建1.30版本的集群
    - X: 对应社区Kubernetes的主要版本
    - Y: 对应社区Kubernetes的次要版本
    - Z: 对应社区Kubernetes的补丁版本
    [- N: 对应CCE补丁版本，关于CCE补丁版本详情，请参见[补丁版本发布记录](https://support.huaweicloud.com/bulletin-cce/cce_10_0405.html)](tag:hws)
    [- N: 对应CCE补丁版本，关于CCE补丁版本详情，请参见[补丁版本发布记录](https://support.huaweicloud.com/intl/zh-cn/bulletin-cce/cce_10_0405.html)](tag:hws_hk)
    
    **取值范围：**
    不涉及
    **默认取值：**
    - 若不配置，默认创建最新版本的集群。
    - 若指定集群基线版本但是不指定具体r版本，则系统默认选择对应集群版本的最新r版本。建议不指定具体r版本由系统选择最新版本。
    
    [>    - Turbo集群支持1.19及以上版本商用。](tag:hws,hws_hk,dt)
    [>    - Turbo集群支持1.23及以上版本商用。](tag:hcs,g42,sbc)
  spec.platformVersion
    string    CCE集群平台版本号，表示集群版本(version)下的内部版本。用于跟踪某一集群版本内的迭代，集群版本内唯一，跨集群版本重新计数。不支持用户指定，集群创建时自动选择对应集群版本的最新平台版本。
    
    platformVersion格式为：cce.X.Y
    - X: 表示内部特性版本。集群版本中特性或者补丁修复，或者OS支持等变更场景。其值从1开始单调递增。
    - Y: 表示内部特性版本的补丁版本。仅用于特性版本上线后的软件包更新，不涉及其他修改。其值从0开始单调递增。
  spec.legacyVersion
    string    **参数解释：**
    CCE集群旧版本（已废弃），无实际功能，仅用于集群version与platformVersion组合展示，该版本号全局内唯一。如集群version为va.b, platformVersion为cce.X.Y，则legacyVersion值为va.b.X-rY。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.description
    string    **参数解释：**
    集群描述，对于集群使用目的的描述，可根据实际情况自定义，默认为空。集群创建成功后可通过接口[更新指定的集群](cce_02_0240.xml)来做出修改，也可在CCE控制台中对应集群的“集群详情”下的“描述”处进行修改。
    **约束限制：**
    仅支持utf-8编码，长度必须小于等于200个字节
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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
  spec.ipv6enable
    boolean    集群是否使用IPv6模式，1.15版本及以上支持。
  spec.offloadCluster
    boolean    CCE Turbo集群
  spec.hostNetwork.vpc
    string    **参数解释：**
    用于创建节点的VPC的ID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    - 方法2：通过虚拟私有云服务的API接口查询。
      [链接请参见[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html)。](tag:hws)
      [链接请参见[查询VPC列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_api01_0003.html)。](tag:hws_hk)
  spec.hostNetwork.subnet
    string    **参数解释：**
    用于创建节点的子网的网络ID。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询，获取响应中neutron_network_id字段的值。
      [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。](tag:hws)
      [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)。](tag:hws_hk)
  spec.hostNetwork.SecurityGroup
    string    集群默认的Node节点安全组ID，不指定该字段系统将自动为用户创建默认Node节点安全组，指定该字段时集群将绑定指定的安全组。Node节点安全组需要放通部分端口来保证正常通信。[详细设置请参考[集群安全组规则配置](https://support.huaweicloud.com/cce_faq/cce_faq_00265.html)。](tag:hws)[详细设置请参考[集群安全组规则配置](https://support.huaweicloud.com/intl/zh-cn/cce_faq/cce_faq_00265.html)。](tag:hws_hk)
  spec.hostNetwork.controlPlaneSecurityGroup
    string    **参数解释：**
    集群控制面节点安全组ID。
    **约束限制：**
    创建成功后自动生成，填写无效。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.hostNetwork.autoGenerateSecurityGroupHardeningConfig.portsToDisable.[N]
    array<string>    **参数解释：**
    自动创建安全组时可选择不开放node节点相关端口，支持单端口和端口段两种形式。示例如下：
    ```
    "portsToDisable": ["22", "4090-4099"]
    ```
    **约束限制：**
    若指定了节点安全组SecurityGroup，该配置项将被忽略。
    只针对CCE Standard和Turbo集群的node安全组生效，不支持master安全组，不支持eni安全组。
    **取值范围：**
    端口号仅支持整数，范围[1-65535]
    **默认取值：**
    不涉及
  spec.containerNetwork.mode
    string    容器网络类型（只可选择其一）
    - overlay_l2：容器隧道网络，通过OVS（OpenVSwitch）为容器构建的overlay_l2网络。
    - vpc-router：VPC网络，使用ipvlan和自定义VPC路由为容器构建的Underlay的l2网络。
    [- eni：云原生网络2.0，深度整合VPC原生ENI弹性网卡能力，采用VPC网段分配容器地址，支持ELB直通容器，享有高性能，创建CCE Turbo集群时指定。](tag:hws,hws_hk,dt,hcs,g42,sbc)
  spec.containerNetwork.cidr
    string    容器网络网段，建议使用网段10.0.0.0/12~19，172.16.0.0/16~19，192.168.0.0/16~19，如存在网段冲突，将会报错。
    
    此参数在集群创建后不可更改，请谨慎选择。（已废弃，如填写cidrs将忽略该cidr）
  spec.containerNetwork.cidrs.[N].cidr
    string    容器网络网段，建议使用网段10.0.0.0/12~19，172.16.0.0/16~19，192.168.0.0/16~19。
  spec.containerNetwork.enableContainerCIDRsReservation
    boolean    **参数解释**：
    VPC容器网段预留。在VPC的默认路由表中添加容器网段路由，避免创建与容器网段冲突的子网。支持的集群版本如下：
    - v1.28.15-r70及以上版本
    - v1.29.15-r30及以上版本
    - v1.30.14-r30及以上版本
    - v1.31.10-r30及以上版本
    - v1.32.6-r30及以上版本
    - v1.33.5-r20及以上版本
    
    **约束限制**：
    仅支持VPC网络模型集群。不支持集群设置不生效。
    **取值范围**：
    - false：不开启VPC容器网段预留
    - true：开启VPC容器网段预留
    
    **默认取值**：
    false
  spec.eniNetwork.eniSubnetId
    string    **参数解释：**
    ENI所在子网的IPv4子网ID。
    **约束限制：**
    暂不支持IPv6。该字段将会被废弃，推荐使用新字段subnets。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
    
    获取方法如下：
    
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找IPv4子网ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询，获取响应中neutron_subnet_id字段的值。
      [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。](tag:hws)
      [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)。](tag:hws_hk)
  spec.eniNetwork.eniSubnetCIDR
    string    ENI子网CIDR(废弃中)
  spec.eniNetwork.subnets.[N].subnetID
    string    **参数解释：**
    用于创建容器网卡的子网的IPv4子网ID。
    **约束限制：**
    暂不支持IPv6
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
    
    获取方法如下：
    
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找IPv4子网ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询，获取响应中neutron_subnet_id字段的值。
    [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。](tag:hws)
    [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)。](tag:hws_hk)
  spec.serviceNetwork.IPv4CIDR
    string    **参数解释：**
    kubernetes clusterIP IPv4 CIDR取值范围。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    默认为"10.247.0.0/16"。
  spec.serviceNetwork.IPv6CIDR
    string    **参数解释：**
    kubernetes clusterIP IPv6 CIDR取值范围。
    **约束限制：**
    仅开启IPV6双栈的Turbo集群支持配置IPv6服务网段。
    **取值范围：**
    不涉及
    **默认取值：**
    Turbo集群默认为"fc00::/112"
    CCE集群默认为"fd00:1234::/120"
  spec.authentication.mode
    string    集群认证模式。
    - kubernetes 1.11及之前版本的集群支持“x509”、“rbac”和“authenticating_proxy”，默认取值为“x509”。
    - kubernetes 1.13及以上版本的集群支持“rbac”和“authenticating_proxy”，默认取值为“rbac”。
  spec.authentication.authenticatingProxy.ca
    string    authenticating_proxy模式配置的x509格式CA证书(base64编码)。当集群认证模式为authenticating_proxy时，此项必须填写。
    
    
    最大长度：1M
  spec.authentication.authenticatingProxy.cert
    string    authenticating_proxy模式配置的x509格式CA证书签发的客户端证书，用于kube-apiserver到扩展apiserver的认证。(base64编码)。当集群认证模式为authenticating_proxy时，此项必须填写。
  spec.authentication.authenticatingProxy.privateKey
    string    authenticating_proxy模式配置的x509格式CA证书签发的客户端证书时对应的私钥，用于kube-apiserver到扩展apiserver的认证。Kubernetes集群使用的私钥尚不支持密码加密，请使用未加密的私钥。(base64编码)。当集群认证模式为authenticating_proxy时，此项必须填写。
  spec.publicAccess.cidrs.[N]
    array<string>    白名单网段。
  spec.billingMode
    integer    集群的计费方式。
    - 0: 按需计费
    [- 1: 包周期](tag:hws,hws_hk)
    
    默认为“按需计费”。
  spec.masters.[N].availabilityZone
    string    **参数解释：**
    控制节点所在的可用区，需要指定可用区（AZ）的名称。
    [CCE支持的可用区请参考[地区和终端节点](https://console.huaweicloud.com/apiexplorer/#/endpoint/CCE)](tag:hws)
    [CCE支持的可用区请参考[地区和终端节点](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE)](tag:hws_hk)
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.masters.[N].flavor
    string    规格
  spec.masters.[N].faultDomain
    string    故障域。
    1. 指定该字段需要当前系统已开启故障域特性，否则校验失败。
    2. 仅单az场景支持且必须显式指定az。
  spec.kubernetesSvcIpRange
    string    服务网段参数，kubernetes clusterIP取值范围，1.11.7版本及以上支持。创建集群时如若未传参，默认为"10.247.0.0/16"。该参数废弃中，推荐使用新字段serviceNetwork，包含IPv4服务网段。
  spec.clusterTags.[N].key
    string    **参数解释：**
    Key值。
    **约束限制：**
    不涉及
    **取值范围：**
    - 不能为空且首尾不能包含空格，最多支持128个字符
    - 可用UTF-8格式表示的任意语种字母、数字和空格
    - 支持部分特殊字符：_.:=+-@
    - 不能以"\_sys\_"开头
    
    **默认取值：**
    不涉及
  spec.clusterTags.[N].value
    string    Value值。
    - 可以为空但不能缺省，最多支持255个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
  spec.kubeProxyMode
    string    服务转发模式，支持以下三种实现：
    
    - nftables：仅1.35集群及以上版本支持。替代iptables的新一代转发模式，规则管理高效、性能更优，原生支持IPv6，适配各类Service规模与集群场景，兼顾高并发短链接与大规模集群需求。
    - iptables：社区传统的kube-proxy模式，完全以iptables规则的方式来实现service负载均衡。该方式最主要的问题是在服务多的时候产生太多的iptables规则，非增量式更新会引入一定的时延，大规模情况下有明显的性能问题。
    - ipvs：主导开发并在社区获得广泛支持的kube-proxy模式，采用增量式更新，吞吐更高，速度更快，并可以保证service更新期间连接保持不断开，适用于大规模场景。
    
    > 1.35及以上版本默认使用nftables转发模式，1.35以下版本默认使用iptables转发模式。
  spec.az
    string    **参数解释：**
    可用区（废弃中）。
    [CCE支持的可用区请参考[地区和终端节点](https://console.huaweicloud.com/apiexplorer/#/endpoint/CCE)。](tag:hws)
    
    [CCE支持的可用区请参考[地区和终端节点](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE)。](tag:hws_hk)
    **约束限制：**
    仅查询接口返回该字段。
  spec.extendParam.clusterAZ
    string    集群控制节点可用区配置。
    
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/endpoint?CCE)](tag:hws)
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/intl/zh-cn/endpoint?CCE)](tag:hws_hk)
      
    - multi_az：多可用区，可选。仅使用高可用集群时才可以配置多可用区。
    - 专属云计算池可用区：用于指定专属云可用区部署集群控制节点。如果需配置专属CCE集群，该字段为必选。
  spec.extendParam.dssMasterVolumes
    string    用于指定控制节点的系统盘和数据盘使用专属分布式存储，未指定或者值为空时，默认使用EVS云硬盘。
    
    如果配置专属CCE集群，该字段为必选，请按照如下格式设置：
    
    ```
    <rootVol.dssPoolID>.<rootVol.volType>;<dataVol.dssPoolID>.<dataVol.volType>
    ```
    
    字段说明：
    - rootVol为系统盘；dataVol为数据盘；
    - dssPoolID为专属分布式存储池ID；
    - volType为专属分布式存储池的存储类型，如SAS、SSD。
    
    样例：c950ee97-587c-4f24-8a74-3367e3da570f.sas;6edbc2f4-1507-44f8-ac0d-eed1d2608d38.ssd
    
    > 非专属CCE集群不支持配置该字段。
  spec.extendParam.enterpriseProjectId
    string    集群所属的企业项目ID。
    >   - 需要开通企业项目功能后才可配置企业项目。
    >   - 集群所属的企业项目与集群下所关联的其他云服务资源所属的企业项目必须保持一致。
  spec.extendParam.kubeProxyMode
    string    服务转发模式，支持以下三种实现：
    
    - nftables：仅1.35集群及以上版本支持。替代iptables的新一代转发模式，规则管理高效、性能更优，原生支持IPv6，适配各类Service规模与集群场景，兼顾高并发短链接与大规模集群需求。
    - iptables：社区传统的kube-proxy模式，完全以iptables规则的方式来实现service负载均衡。该方式最主要的问题是在服务多的时候产生太多的iptables规则，非增量式更新会引入一定的时延，大规模情况下有明显的性能问题
    - ipvs：主导开发并在社区获得广泛支持的kube-proxy模式，采用增量式更新，吞吐更高，速度更快，并可以保证service更新期间连接保持不断开，适用于大规模场景。
    
    > 此参数已废弃，若同时指定此参数和ClusterSpec下的kubeProxyMode，以ClusterSpec下的为准。
  spec.extendParam.clusterExternalIP
    string    **参数解释：**
    集群控制节点弹性公网IP，绑定后可以通过该弹性公网IP访问集群管控面API。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.extendParam.alpha.cce/fixPoolMask
    string    容器网络固定IP池掩码位数，仅vpc-router网络支持。
    
    该参数决定节点可分配容器IP数量，与创建节点时设置的maxPods参数共同决定节点最多可以创建多少个Pod，
    具体请参见[节点最多可以创建多少Pod](maxPods.xml)。
    
     整数字符传取值范围: 24 ~ 28
  spec.extendParam.decMasterFlavor
    string    专属CCE集群指定可控制节点的规格。
  spec.extendParam.dockerUmaskMode
    string    集群默认Docker的UmaskMode配置，可取值为secure或normal，不指定时默认为normal。
  spec.extendParam.kubernetes.io/cpuManagerPolicy
    string    集群CPU管理策略。取值为none（或空值）或static，默认为none（或空值）。
    - none(或空值)：关闭工作负载实例独占CPU核的功能，优点是CPU共享池的可分配核数较多
    - static：支持给节点上的工作负载实例配置CPU独占，适用于对CPU缓存和调度延迟敏感的工作负载[，Turbo集群下仅对普通容器节点有效，安全容器节点无效](tag:hws,hws_hk,dt,g42,sbc)。
  spec.extendParam.orderID
    string    订单ID，集群付费类型为自动付费包周期类型时，响应中会返回此字段(仅创建场景涉及)。
  spec.extendParam.periodType
    string    - month：月
    - year：年
    > 作为请求参数，billingMode为1（包周期）时生效，且为必选。
    > 作为响应参数，仅在创建包周期集群时返回。
  spec.extendParam.periodNum
    integer    订购周期数，取值范围：
    - periodType=month（周期类型为月）时，取值为[1-9]。
    - periodType=year（周期类型为年）时，取值为1-3。
    > 作为请求参数，billingMode为1时生效，且为必选。
    > 作为响应参数，仅在创建包周期集群时返回。
  spec.extendParam.isAutoRenew
    string    是否自动续订
    - “true”：自动续订
    - “false”：不自动续订
    > billingMode为1时生效，不填写此参数时默认不会自动续费。
  spec.extendParam.isAutoPay
    string    是否自动扣款
    - “true”：自动扣款
    - “false”：不自动扣款
    > billingMode为1时生效，不填写此参数时默认不会自动扣款。
  spec.extendParam.upgradefrom
    string    **参数解释：**
    记录集群通过何种升级方式升级到当前版本。
    **约束限制：**
    仅查询接口返回该字段
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.supportIstio
    boolean    支持Istio
  spec.enableMasterVolumeEncryption
    boolean    集群控制节点系统盘、数据盘加密。默认使用AES_256加密算法。CCE、Turbo集群1.25及以上版本开始支持。集群创建后不支持修改。开启后存在一定的磁盘读写性能损耗。
  spec.enableDistMgt
    boolean    集群开启对分布式云支持。创建CCE Turbo集群时，可在创建集群过程中，开启对分布式云(cloudpond)支持。
  spec.deletionProtection
    boolean    集群删除保护，默认为false关闭，如果开启后用户将无法删除该集群。
  spec.configurationsOverride.[N].name
    string    组件名称
  spec.configurationsOverride.[N].configurations.[N].name
    string    **参数解释：**
    组件配置参数名称。
    
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0652.html)。](tag:hws)
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0652.html)。](tag:hws_hk)
    **约束限制：**
    若指定了不支持的组件或组件不支持的参数，该配置项将被忽略。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.configurationsOverride.[N].configurations.[N].value
    object    **参数解释：**
    组件配置参数值。
    
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/usermanual-cce/cce_10_0652.html)。](tag:hws)
    [当前集群支持的可配置组件及其参数详见[修改CCE集群配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0213.html)，当前节点池支持的可配置组件及其参数详见[修改节点池配置](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0652.html)。](tag:hws_hk)
    **约束限制：**
    若指定了不支持的组件或组件不支持的参数，该配置项将被忽略。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.clusterOps.alarm.topics.[N]
    array<string>    **参数解释：**
    联系组列表。填写SMN主题名称，通过配置告警联系组，分组管理订阅终端，接收告警信息。
    **约束限制：**
    不涉及
  spec.clusterOps.alarm.alarmRuleTemplateId
    string    **参数解释：**
    开启告警助手时传入告警模板ID。默认采用容器场景下的告警规则模板。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.clusterOps.alarm.promInstanceID
    string    **参数解释：**
    开启告警助手时传入AOM普罗实例的id。若未安装普罗插件或者未对接AOM实例，此参数无需指定，告警中心将不会创建指标类告警规则。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.clusterOps.alarm.promEnterpriseProjectID
    string    **参数解释：**
    开启告警助手时传入AOM普罗实例的企业项目id。若未安装普罗插件或者未对接AOM实例，此参数无需指定，告警中心将不会创建指标类告警规则。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.enableAutopilot
    boolean    **参数解释：**
    是否为Autopilot集群。
    **约束限制：**
    不涉及
    **取值范围：**
    - true: 创建Autopilot类型集群
    - false: 创建CCE/Turbo类型集群
    
    **默认取值：**
    默认false
  spec.enableAutoResizing
    boolean    **参数解释：**
    是否启用CCE Standard/Turbo集群自动升配功能。
    **约束限制：**
    当前集群自动升配功能受限开放。
    集群支持范围：
    - 版本范围：v1.27及以上
    - 规格范围：cce.s2.*规格的集群支持启用自动升配
    
    **取值范围：**
    - true: 启用自动升配能力
    - false: 禁用自动升配能力
    
    **默认取值：**
    默认false
  spec.encryptionConfig.mode
    string    **参数解释**：
    加密模式，取值为Default或KMS。默认为Default，即使用cce本地密钥加密。若使用KMS加密模式则使用用户自定义密钥或默认密钥加密secret资源。 若用户在创建时未填写，则集群查询接口中默认会返回Default。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围：[Default, KMS];
    **默认取值**：
    Default
  spec.encryptionConfig.kmsKeyID
    string    **参数解释**：
    kms密钥ID
    - 集群创建API中，如果mode字段设置为Default，无需填写该字段；如果mode字段设置为KMS，则支持填写该字段。若字段为空，则默认使用KMS默认密钥进行填充，默认密钥不存在时云服务将自动为用户创建cce/default默认密钥。 用户需使用真实存在的KMS密钥，并且在集群生命周期结束前，禁止删除、禁用密钥等操作，防止集群功能异常（集群设置该密钥后不允许修改）。 
    - 集群查询API中，如果mode字段设置为Default，则该字段返回为空；若mode字段设置为KMS，则该字段为具体的密钥ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.certificateAuthority.data
    string    **参数解释：**
    Base64编码的CCE集群根证书
    **约束限制：**
    该字段仅在获取指定的集群时返回
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.secretConfig.disableDefaultAddonCredSecret
    boolean    **参数解释：**
    是否在集群中禁用默认插件凭证（paas.elb、paas.aksk secret）。该Secret的data内容是临时AK/SK数据，部分插件在未配置自定义委托时会使用它作为IAM凭证访问其他云服务。
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/usermanual-cce/cce_10_1111.html)。](tag:hws)
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_1111.html)。](tag:hws_hk)
    **约束限制：**
    仅当集群中所有需要访问云服务的插件均已配置自定义委托后，才能禁用该Secret。
    **取值范围：**
    - true: 禁用
    - false: 启用
    
    **默认取值：**
    新建集群默认true
  spec.secretConfig.disableNodeAgencyCredSecret
    boolean    **参数解释：**
    是否在集群中禁用节点凭证（node-agency-cred secret）。该Secret的data内容是临时AK/SK数据，节点上安装的系统组件默认使用该凭证。
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/usermanual-cce/cce_10_1111.html)。](tag:hws)
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_1111.html)。](tag:hws_hk)
    **约束限制：**
    需确保已为每个节点/节点池配置委托，且委托至少具备cce:node:get、cce::assumeAgencyForPodIdentity权限，否则禁用该Secret会导致节点安装、运行异常。
    **取值范围：**
    - true: 禁用
    - false: 启用
    
    **默认取值：**
    false
  spec.secretConfig.disableDefaultImagePullSecret
    boolean    **参数解释：**
    是否在集群中禁用默认镜像访问凭证（default-secret secret）。该Secret的data内容是SWR临时登录指令，用于SWR的私有镜像拉取。
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/usermanual-cce/cce_10_1111.html)。](tag:hws)
    [更多信息请参见[禁用集群中静态存储的临时凭据说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_1111.html)。](tag:hws_hk)
    **约束限制：**
    需确保集群中的工作负载不使用default-secret作为镜像拉取凭证（配置了镜像免密下载或者使用自定义镜像拉取凭证），否则禁用该Secret后可能会导致镜像拉取失败。
    **取值范围：**
    - true: 禁用
    - false: 启用
    
    **默认取值：**
    false
  status.phase
    string    集群状态，取值如下
    - Available：可用，表示集群处于正常状态。
    - Unavailable：不可用，表示集群异常，需手动删除。
    - ScalingUp：扩容中，表示集群正处于扩容过程中。
    - ScalingDown：缩容中，表示集群正处于缩容过程中。
    - Creating：创建中，表示集群正处于创建过程中。
    - Deleting：删除中，表示集群正处于删除过程中。
    - Upgrading：升级中，表示集群正处于升级过程中。
    - Resizing：规格变更中，表示集群正处于变更规格中。
    - RollingBack：回滚中，表示集群正处于回滚过程中。
    - RollbackFailed：回滚异常，表示集群回滚异常。
    - Hibernating：休眠中，表示集群正处于休眠过程中。
    - Hibernation：已休眠，表示集群正处于休眠状态。
    - Awaking：唤醒中，表示集群正处于从休眠状态唤醒的过程中。
    - Empty：集群无任何资源（已废弃）
    - Error：错误，表示集群资源异常，可尝试手动删除。
  status.jobID
    string    **参数解释：**
    任务ID，集群当前状态关联的任务ID。当前支持:
    - 创建集群时返回关联的任务ID，可通过任务ID查询创建集群的附属任务信息；
    - 删除集群或者删除集群失败时返回关联的任务ID，此字段非空时，可通过任务ID查询删除集群的附属任务信息。
    
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    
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
  status.conditions.[N].type
    string    **参数解释**：
    状态类型。
    **约束限制**：
    不涉及
    **取值范围**：
    - "AgencyAvailable": CCE集群自定义委托的状态。
    - "ClusterCertificate": CCE集群证书的状态。
    - "ClusterCustomCertificate": CCE集群自有证书的状态。
    - "CertificateRotation": CCE集群证书更新的状态。
    - "CustomCertificateRotation": CCE集群自有证书更新的状态。
    - "OpenIDConnectProcessing": CCE集群开启OIDC特性处理中状态。
    - "OpenIDConnectProcessSuccess": CCE集群开启OIDC特性成功状态。
    - "OpenIDConnectProcessFailed": CCE集群开启OIDC特性失败状态。
    
    **默认取值**：
    不涉及
  status.conditions.[N].status
    string    **参数解释**：
    Condition当前状态。
    **约束限制**：
    不涉及
    **取值范围**：
    - "True"
    - "False"
    
    **默认取值**：
    不涉及
  status.conditions.[N].lastProbeTime
    string    **参数解释**：
    上次状态检查时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.conditions.[N].lastTransitTime
    string    **参数解释**：
    上次状态变更时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.conditions.[N].reason
    string    **参数解释**：
    上次状态变更原因。
    **约束限制**：
    不涉及
    **取值范围**：
    - type为ClusterCertificate、ClusterCustomCertificate时取值范围：
      - CertificateValid：证书状态正常
      - CertificateExpiringWithin180Days：证书有效期低于180天
      - CertificateExpiringWithin30Days：证书有效期低于30天
      - CertificateExpired：证书已过期
    - type为CertificateRotation、CustomCertificateRotation时取值范围：
      - RotationInProgress：更新中
      - RotationSucceeded：更新成功
      - RotationFailed：更新失败
    
    **默认取值**：
    不涉及
  status.conditions.[N].message
    string    **参数解释**：
    Condition详细描述。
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
  "kind": "Cluster",
  "metadata": {
    "alias": "cluster",
    "annotations": {
      "jobid": "bd42f724-87f3-11ec-b5e5-0255ac101514",
      "resourceJobId": "bce99f78-87f3-11ec-b5e5-0255ac101514"
    },
    "creationTimestamp": "2022-02-07 08:55:45.785425492 +0000 UTC",
    "name": "cluster",
    "uid": "bce956e1-87f3-11ec-b5e5-0255ac101514",
    "updateTimestamp": "2022-02-07 08:55:45.78542824 +0000 UTC"
  },
  "spec": {
    "authentication": {
      "authenticatingProxy": {},
      "mode": "rbac"
    },
    "billingMode": 0,
    "category": "CCE",
    "containerNetwork": {
      "cidr": "10.0.0.0/16",
      "cidrs": [
        {
          "cidr": "10.0.0.0/16"
        }
      ],
      "mode": "vpc-router"
    },
    "eniNetwork": {},
    "extendParam": {
      "alpha.cce/fixPoolMask": "25",
      "enterpriseProjectId": "0",
      "kubeProxyMode": "iptables",
      "orderID": ""
    },
    "flavor": "cce.s2.small",
    "hostNetwork": {
      "subnet": "ca964acf-8468-4735-8229-97940ef6c881",
      "vpc": "030bfb19-5fa7-42ad-8a0d-c0721d268867"
    },
    "kubeProxyMode": "iptables",
    "kubernetesSvcIpRange": "10.247.0.0/16",
    "platformVersion": "cce.5.0",
    "type": "VirtualMachine",
    "version": "v1.19.10-r0"
  },
  "status": {
    "jobID": "bd42f724-87f3-11ec-b5e5-0255ac101514",
    "phase": "Creating"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
