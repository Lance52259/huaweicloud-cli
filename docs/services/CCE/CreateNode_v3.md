# CreateNode

该API用于在指定集群下创建节点。
> - 若无集群，请先[创建集群](cce_02_0236.xml)。
> - 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --nodepoolScaleUp
    optional    string    query    **参数解释**：
    标明是否为nodepool扩容下发的创建节点请求。若为“NodepoolScaleUp”将根据当前集群子网实际能支持的用户节点数自动更新本次创建节点的个数，比如集群子网仅能支持的用户节点个数为1，当请求创建节点的个数大于1时，将自动调整为创建1个节点。若不为“NodepoolScaleUp”将自动更新对应节点池的实例数。
    **约束限制**：
    不涉及
    **取值范围**：
    - NodepoolScaleUp：表示节点池扩容创建节点
    
    **默认取值**：
    无
  --apiVersion
    required    string    body    **参数解释**：
    API版本
    **约束限制**：
    该值不可修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  --kind
    required    string    body    **参数解释**：
    API类型
    **约束限制**：
    该值不可修改
    **取值范围**：
    不涉及
    **默认取值**：
    Node
  --spec.az
    required    string    body    待创建节点所在的可用区，需要指定可用区（AZ）的名称，不填或者填random选择随机可用区。
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/endpoint?CCE)](tag:hws)
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/intl/zh-cn/endpoint?CCE)](tag:hws_hk)
  --spec.flavor
    required    string    body    节点的规格，CCE支持的节点规格请参考[节点规格说明](https://support.huaweicloud.com/api-cce/cce_02_0368.html)获取。
  --spec.rootVolume.size
    required    integer    body    **参数解释**：
    磁盘大小，单位为GiB。
    **约束限制**：
    不涉及
    **取值范围**：
    - 系统盘取值范围：40~1024
    [- 数据盘取值范围：100~32768](tag:sbc,hk_sbc,ctc,cmcc,g42,tm,hk_tm,hk_g42,hcso)
    [- 第一块数据盘取值范围：20~32768(当缺省磁盘初始化配置管理参数storage时，数据盘取值范围：100-32768)](tag:hws,hws_hk)
    [- 第一块数据盘取值范围：100~32768](tag:hcs)
    [- 其他数据盘取值范围：10~32768(当缺省磁盘初始化配置管理参数storage时，数据盘取值范围：100-32768)](tag:hws,hws_hk,hcs)
    [> 从v1.28版本集群开始，系统盘取值范围支持20~1024GiB](tag:hws,hws_hk)
    
    **默认取值**：
    不涉及
  --spec.rootVolume.volumetype
    required    string    body    磁盘类型，取值请参见创建云服务器 中“root_volume字段数据结构说明”。
    
    - SAS：高IO，是指由SAS存储提供资源的磁盘类型。
    - SSD：超高IO，是指由SSD存储提供资源的磁盘类型。
    - SATA：普通IO，是指由SATA存储提供资源的磁盘类型。EVS已下线SATA磁盘，仅存量节点有此类型的磁盘。
    [- ESSD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- GPSDD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- ESSD2：极速型SSD V2云硬盘，是指由极速型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [- GPSSD2：通用型SSD V2云硬盘，是指由通用型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [> 了解不同磁盘类型的详细信息，链接请参见[创建云服务器](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。](tag:hws)
  --metadata.annotations.{*}
    optional    string    body    **参数解释**：
    CCE自有节点注解，非Kubernetes原生annotations，格式为key/value键值对。
    > Annotations不用于标识和选择对象。Annotations中的元数据可以是small或large，structured或unstructured，并且可以包括标签不允许使用的字符。
    
    **约束限制**：
    仅用于查询，不支持请求时传入，填写无效。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
    
    示例：
    ```
    "annotations": {
      "key1" : "value1",
      "key2" : "value2"
    }
    ```
  --metadata.creationTimestamp
    optional    string    body    **参数解释**：
    节点创建时间。
    **约束限制**：
    创建成功后自动生成，填写无效。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.labels.{*}
    optional    string    body    **参数解释**：
    CCE自有节点标签，非Kubernetes原生labels。
    > 标签可用于选择对象并查找满足某些条件的对象集合，格式为key/value键值对。
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
    
    示例：
    
    ```
    "labels": {
      "key" : "value"
    }
    ```
  --metadata.name
    optional    string    body    **参数解释**：
    节点名称
    **约束限制**：
    - 命名规则：以小写字母开头，由小写字母、数字、中划线(-)、点(.)组成，长度范围1-56位，且不能以中划线(-)结尾。
    - 若name未指定或指定为空字符串，则按照默认规则生成节点名称。默认规则为：“集群名称-随机字符串”，若集群名称过长，则只取前36个字符。
    - 若节点数量(count)大于1时，则按照默认规则会在用户输入的节点名称末尾添加随机字符串。默认规则为：“用户输入名称-随机字符串”，若用户输入的节点名称长度范围超过50位时，系统截取前50位，并在末尾添加随机字符串。
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.ownerReferences.hyperNodeID
    optional    string    body    **参数解释**：
    超节点ID。如果节点不属于超节点，此字段不展示。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.ownerReferences.hyperNodeName
    optional    string    body    **参数解释**：
    超节点名称。如果节点不属于超节点，此字段不展示。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.ownerReferences.nodepoolID
    optional    string    body    **参数解释**：
    节点池ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    创建成功后自动生成，填写无效。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.ownerReferences.nodepoolName
    optional    string    body    **参数解释**：
    节点池名称
    **约束限制**：
    创建成功后自动生成，填写无效。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.uid
    optional    string    body    **参数解释**：
    节点ID，资源唯一标识。
    **约束限制**：
    创建成功后自动生成，填写无效
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --metadata.updateTimestamp
    optional    string    body    **参数解释**：
    节点更新时间。
    **约束限制**：
    创建成功后自动生成，填写无效。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.billingMode
    optional    integer    body    **参数解释**：
    节点的计费模式。
    **约束限制**：
    不涉及
    **取值范围**：
    -  0: 按需付费
    [- 1: 包周期](tag:hws,hws_hk)
    [- 2: 已废弃：自动付费包周期](tag:hws,hws_hk)
    
    **默认取值**：
    0
  --spec.count
    optional    integer    body    **参数解释**：
    批量创建时节点的个数。
    **约束限制**：
    - 作用于节点池时该项可以不填写。
    - 创建、更新节点池场景返回中无该参数。
    - 创建节点时该参数为必填参数
    
    **取值范围**：
    必须为大于等于1，小于等于最大限额的正整数。
    **默认取值**：
    不涉及
  --spec.dataVolumes.[N].cluster_id
    optional    string    body    云服务器系统盘对应的存储池的ID。仅用作专属云集群，专属分布式存储DSS的存储池ID，即dssPoolID。
    
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws)
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/intl/zh-cn/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws_hk)
  --spec.dataVolumes.[N].cluster_type
    optional    string    body    云服务器系统盘对应的磁盘存储类型。仅用作专属云集群，固定取值为dss。
  --spec.dataVolumes.[N].extendParam.{*}
    optional    object    body    **参数解释**：
    磁盘扩展参数，取值请参见创建云服务器中“extendparam”参数的描述。
    [链接请参见[创建磁盘的extendparam字段数据结构说明](https://support.huaweicloud.com/api-ecs/zh-cn_topic_0167957246.html#section8)。](tag:hws)
    [链接请参见[创建磁盘的extendparam字段数据结构说明](https://support.huaweicloud.com/intl/zh-cn/api-ecs/zh-cn_topic_0167957246.html#section8)。](tag:hws_hk)
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.dataVolumes.[N].hw:passthrough
    optional    boolean    body    - 使用SDI规格创建虚拟机时请关注该参数，如果该参数值为true，说明创建的为SCSI类型的卷
    - 节点池类型为ElasticBMS时，此参数必须填写为true
    - 如存在节点规格涉及本地盘并同时使用云硬盘场景时，请设置磁盘初始化配置管理参数，参见[节点磁盘挂载](node_storage_example.xml)。
  --spec.dataVolumes.[N].iops
    optional    integer    body    给云硬盘配置iops，购买GPSSD2、ESSD2类型的云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2、ESSD2类型的iops大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  --spec.dataVolumes.[N].metadata.__system__cmkid
    optional    string    body    用户主密钥ID，是metadata中的表示加密功能的字段，与__system__encrypted配合使用。
  --spec.dataVolumes.[N].metadata.__system__encrypted
    optional    string    body    表示云硬盘加密功能的字段，'0'代表不加密，'1'代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  --spec.dataVolumes.[N].size
    optional    integer    body    **参数解释**：
    磁盘大小，单位为GiB。
    **约束限制**：
    不涉及
    **取值范围**：
    - 系统盘取值范围：40~1024
    [- 数据盘取值范围：100~32768](tag:sbc,hk_sbc,ctc,cmcc,g42,tm,hk_tm,hk_g42,hcso)
    [- 第一块数据盘取值范围：20~32768(当缺省磁盘初始化配置管理参数storage时，数据盘取值范围：100-32768)](tag:hws,hws_hk)
    [- 第一块数据盘取值范围：100~32768](tag:hcs)
    [- 其他数据盘取值范围：10~32768(当缺省磁盘初始化配置管理参数storage时，数据盘取值范围：100-32768)](tag:hws,hws_hk,hcs)
    [> 从v1.28版本集群开始，系统盘取值范围支持20~1024GiB](tag:hws,hws_hk)
    
    **默认取值**：
    不涉及
  --spec.dataVolumes.[N].throughput
    optional    integer    body    给云硬盘配置吞吐量，单位是MiB/s，购买GPSSD2类型云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2类型的吞吐量大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  --spec.dataVolumes.[N].volumetype
    optional    string    body    磁盘类型，取值请参见创建云服务器 中“root_volume字段数据结构说明”。
    
    - SAS：高IO，是指由SAS存储提供资源的磁盘类型。
    - SSD：超高IO，是指由SSD存储提供资源的磁盘类型。
    - SATA：普通IO，是指由SATA存储提供资源的磁盘类型。EVS已下线SATA磁盘，仅存量节点有此类型的磁盘。
    [- ESSD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- GPSDD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- ESSD2：极速型SSD V2云硬盘，是指由极速型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [- GPSSD2：通用型SSD V2云硬盘，是指由通用型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [> 了解不同磁盘类型的详细信息，链接请参见[创建云服务器](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。](tag:hws)
  --spec.dedicatedHostId
    optional    string    body    **参数解释**：
    指定DeH主机的ID，将节点调度到自己的DeH上。
    **约束限制**：
    创建节点池添加节点时不支持该参数。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.ecsGroupId
    optional    string    body    **参数解释**：
    云服务器组ID，若指定，将节点创建在该云服务器组下。
    **约束限制**：
    创建、更新节点池时该配置不会生效，若要保持节点池中的节点都在同一个云服务器组内，请在节点池 nodeManagement 字段中配置。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.DockerLVMConfigOverride
    optional    string    body    Docker数据盘配置项（已废弃，请使用storage字段）。默认配置示例如下：
    
    ```
    "DockerLVMConfigOverride":"dockerThinpool=vgpaas/90%VG;kubernetesLV=vgpaas/10%VG;diskType=evs;lvType=linear"
    ```
    
    默认配置在无VD类型磁盘时，会由于数据盘查找失败而出错，请根据真实盘符类型填写diskType。
    包含如下字段：
      - userLV（可选）：用户空间的大小，示例格式：vgpaas/20%VG
      - userPath（可选）：用户空间挂载路径，示例格式：/home/wqt-test
      - diskType：磁盘类型，目前只有evs、hdd和ssd三种格式
      - lvType：逻辑卷的类型，目前支持linear和striped两种，示例格式：striped
      - dockerThinpool：Docker盘的空间大小，示例格式：vgpaas/60%VG
      - kubernetesLV：Kubelet空间大小，示例格式：vgpaas/20%VG
  --spec.extendParam.agency_name
    optional    string    body    委托的名称。
    
    委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以为CCE节点提供访问云服务器的临时凭证。
    作为响应参数仅在创建节点传入时返回该字段。
  --spec.extendParam.alpha.cce/NodeImageID
    optional    string    body    **参数解释**：
    节点自定义镜像ID，从IMS控制台获取，需要使用自定义镜像时使用此参数。
    **约束限制**：
    不涉及
    [> - 若指定了extendParam中的securityReinforcementType参数为cybersecurity，节点将开启安全等保加固功能，则节点的操作系统类型必须使用HCE2.0。](tag:hws)
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.alpha.cce/postInstall
    optional    string    body    安装后执行脚本
    > 输入的值需要经过Base64编码，方法为echo -n "待编码内容" | base64。
  --spec.extendParam.alpha.cce/preInstall
    optional    string    body    安装前执行脚本
    > 输入的值需要经过Base64编码，方法为echo -n "待编码内容" | base64
  --spec.extendParam.chargingMode
    optional    integer    body    节点的计费模式。已废弃，请使用NodeSpec中的billingMode字段。
  --spec.extendParam.containerBaseSize
    optional    integer    body    **参数解释**：
    节点上单容器的可用磁盘空间大小，单位G。
    CCE节点容器运行时空间配置请参考[数据盘空间分配说明](cce_01_0341.xml)。
    **约束限制**：
    - Devicemapper模式下建议containerBaseSize配置不超过80G，设置过大时可能会导致容器运行时初始化时间过长而启动失败，若对容器磁盘大小有特殊要求，可考虑使用挂载外部或本地存储方式代替；Devicemapper模式在新版中仅有共池裸机使用，已逐步废弃。
    - containerBaseSize设置仅在新版本集群（v1.23.14-r0/v1.25.9-r0/v1.27.6-r0/v1.28.4-r0及以上）的EulerOS[/HCEOS2.0](tag:hws,hws_hk,ctc,cmcc)节点上生效。
    - 更新节点池时，不支持更新此参数。
    
    **取值范围**：
    10-500。
    **默认取值**：
    不配置该值或值为0时将使用默认值：
    - Devicemapper模式下默认值为10；
    - OverlayFS模式默认不限制单容器可用空间大小。
  --spec.extendParam.dockerBaseSize
    optional    integer    body    **参数解释**：
    节点上单容器的可用磁盘空间大小（已废弃，请优先使用containerBaseSize参数），单位G。
    CCE节点容器运行时空间配置请参考[数据盘空间分配说明](cce_01_0341.xml)。
    **约束限制**：
    - Devicemapper模式下建议dockerBaseSize配置不超过80G，设置过大时可能会导致容器运行时初始化时间过长而启动失败，若对容器磁盘大小有特殊要求，可考虑使用挂载外部或本地存储方式代替。
    - dockerBaseSize设置仅在v1.19.16-r0、v1.21.3-r0、v1.23.3-r0及以上的集群版本中的EulerOS[/HCEOS2.0](tag:hws,hws_hk,ctc,cmcc)节点上生效。
    
    **取值范围**：
    10-500。
    **默认取值**：
    不配置该值或值为0时将使用默认值：
    - Devicemapper模式下默认值为10；
    - OverlayFS模式默认不限制单容器可用空间大小。
  --spec.extendParam.ecs:performancetype
    optional    string    body    **参数解释**：
    云服务器规格的分类。响应中会返回此字段。
    **约束限制**：
    不涉及
    **取值范围**：
    请参考ECS API参考手册中“查询规格详情和规格扩展信息列表”接口的ecs:performancetype参数说明，以了解云服务器的规格类型。
      [链接请参见[查询规格详情和规格扩展信息列表](https://support.huaweicloud.com/api-ecs/zh-cn_topic_0020212656.html)](tag:hws)
      [链接请参见[查询规格详情和规格扩展信息列表](https://support.huaweicloud.com/intl/zh-cn/api-ecs/zh-cn_topic_0020212656.html)](tag:hws_hk)
    **默认取值**：
    不涉及
  --spec.extendParam.init-node-password
    optional    string    body    **参数解释**：
    节点密码，仅作为响应参数时，固定展示星号，节点池场景响应返回中无该参数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.isAutoPay
    optional    string    body    是否自动扣款
    
    - “true”：自动扣款
    - “false”：不自动扣款
    
    > billingMode为1或2（已废弃）时生效，billingMode为1时不填写此参数时默认不会自动扣款。（已废弃：billingMode为2时不填写此参数时默认会自动扣款）
  --spec.extendParam.isAutoRenew
    optional    string    body    是否自动续订
    - “true”：自动续订
    - “false”：不自动续订
    > billingMode为1或2（已废弃）时生效，不填写此参数时默认不会自动续费。
  --spec.extendParam.kubeReservedCpu
    optional    integer    body    **参数解释**：
    节点CPU预留，Kubernetes相关组件预留值。单位为mcore。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
    **约束限制**：
    kubeReservedCpu，systemReservedCpu之和小于节点池中节点最小CPU规格的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.kubeReservedMem
    optional    integer    body    节点内存预留，Kubernetes相关组件预留值。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
  --spec.extendParam.kubeReservedPid
    optional    integer    body    **参数解释**：
    节点PID预留，Kubernetes相关组件预留值。目的是为Kubernetes系统守护进程（如kubelet、container runtime等）预留指定数量的进程ID。
    **约束限制**：
    kubeReservedPid，systemReservedPid之和小于linux PID数量上限的50%。[不同OS的kernel.pid_max可能并不相同，具体请参见[修改节点进程 ID数量上限kernel.pid_max](https://support.huaweicloud.com/usermanual-cce/cce_10_0401.html#section1)](tag:hws)
    **取值范围**：
    [0,2097152] 注：CCE仅校验kernel.pid_max为4194304的场景，2022年1月30日及之前创建的节点和部分OS的kernel.pid_max会有所不同，若您更新过kernel.pid_max也需要保证kubeReservedPid，systemReservedPid之和小于linux PID数量上限。
    **默认取值**：
    不涉及
  --spec.extendParam.kubeReservedStorage
    optional    integer    body    **参数解释**：
    节点临时存储空间预留，Kubernetes组件预留值。目的是为Kubernetes系统守护进程（如kubelet、container runtime等）预留临时存储。单位为Gi。
    **约束限制**：
    kubeReservedStorage，systemReservedStorage之和小于容器组件所使用硬盘空间的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.marketType
    optional    string    body    **参数解释**：
    创建竞价实例时，需指定该参数的值为“spot”。
    **约束限制**：
    仅当billingMode=0时此参数生效
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.maxPods
    optional    integer    body    节点最大允许创建的实例数(Pod)，该数量包含系统默认实例，通用取值范围为16~256，节点运行时子类别为安全运行时v2(kuasar-vmm)场景取值范围为16~1024。
    
    该设置的目的为防止节点因管理过多实例而负载过重，请根据您的业务需要进行设置。
    
    节点可以创建多少个Pod，受多个参数影响，具体请参见[节点最多可以创建多少Pod](maxPods.xml)。
  --spec.extendParam.nicMultiqueue
    optional    string    body    - 弹性网卡队列数配置，默认配置示例如下：
    
    ```
    "[{\"queue\":4}]"
    ```
    
    包含如下字段：
    - queue: 弹性网卡队列数。
    - 仅在turbo集群的BMS节点时，该字段才可配置。
    - 当前支持可配置队列数以及弹性网卡数：{"1":128, "2":92, "4":92, "8":32, "16":16,"28":9}, 既1弹性网卡队列可绑定128张弹性网卡，2队列弹性网卡可绑定92张，以此类推。
    - 弹性网卡队列数越多，性能越强，但可绑定弹性网卡数越少，请根据您的需求进行配置（创建后不可修改）。
  --spec.extendParam.nicThreshold
    optional    string    body    - 弹性网卡预绑定比例配置，默认配置示例如下：
    ```
    "0.3:0.6"
    ```
      - 第一位小数：预绑定低水位，弹性网卡预绑定的最低比例（最小预绑定弹性网卡数 = ⌊节点的总弹性网卡数 * 预绑定低水位⌋）
      - 第二位小数：预绑定高水位，弹性网卡预绑定的最高比例（最大预绑定弹性网卡数 = ⌊节点的总弹性网卡数 * 预绑定高水位⌋）
      - BMS节点上绑定的弹性网卡数：Pod正在使用的弹性网卡数 + 最小预绑定弹性网卡数 < BMS节点上绑定的弹性网卡数 < Pod正在使用的弹性网卡数 + 最大预绑定弹性网卡数
      - BMS节点上当预绑定弹性网卡数 < 最小预绑定弹性网卡数时：会绑定弹性网卡，使得预绑定弹性网卡数 = 最小预绑定弹性网卡数
      - BMS节点上当预绑定弹性网卡数 > 最大预绑定弹性网卡数时：会定时解绑弹性网卡（约2分钟一次），直到预绑定弹性网卡数 = 最大预绑定弹性网卡数
      - 取值范围：[0.0, 1.0]; 一位小数; 低水位 <= 高水位
    - 仅在turbo集群的BMS节点时，该字段才可配置。
    - 弹性网卡预绑定能加快工作负载的创建，但会占用IP，请根据您的需求进行配置。
  --spec.extendParam.offloadNode
    optional    string    body    是否为CCE Turbo集群节点。
  --spec.extendParam.orderID
    optional    string    body    **参数解释**：
    订单ID。
    **约束限制**：
    节点付费类型为自动付费包周期类型时，响应中会返回此字段(仅创建场景涉及)，节点池场景响应返回中无该参数。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.periodNum
    optional    integer    body    订购周期数，取值范围：
    - periodType=month（周期类型为月）时，取值为[1-9]。
    - periodType=year（周期类型为年）时，取值为1。
    > 作为请求参数，billingMode为1或2（已废弃）时生效，且为必选。
    > 作为响应参数，仅在创建包周期节点时返回。
  --spec.extendParam.periodType
    optional    string    body    - month：月
    - year：年
    > 作为请求参数，billingMode为1（包周期）或2（已废弃：自动付费包周期）时生效，且为必选。
    > 作为响应参数，仅在创建包周期节点时返回。
  --spec.extendParam.productID
    optional    string    body    **参数解释**：
    产品ID。
    **约束限制**：
    节点付费类型为自动付费包周期类型或者节点池类型是包周期节点池时，响应中会返回此字段。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.publicKey
    optional    string    body    **参数解释**：
    节点的公钥，应用于ssh密钥登录。
    **约束限制**：
    - 当选择使用密钥对方式登录节点时该配置无效
    - 创建、更新节点池场景不支持该参数
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.securityReinforcementType
    optional    string    body    **参数解释**：
    指定节点安全加固类型，当前仅支持HCE2.0镜像等保2.0三级安全加固。 等保加固会对身份鉴别、访问控制、安全审计、入侵防范、恶意代码防范进行检查并加固。[详情请参见[Huawei Cloud EulerOS 2.0等保2.0三级版镜像概述](https://support.huaweicloud.com/productdesc-hce/hce_sec_0001.html)。](tag:hws)
    若未指定此参数，则尝试用原有的值补全。如：原先HCE2.0镜像已配置安全加固，更新节点池时未指定此参数，则仍旧保持安全加固配置，若要取消，需显式指定参数值为"null"。
    **约束限制**：
    不涉及
    **取值范围**：
    - 空值：表示不开启等保加固
    - cybersecurity：表示开启等保加固
    
    **默认取值**：
    不涉及
  --spec.extendParam.serverMetadataHttpTokens
    optional    string    body    **参数解释**：
    是否要求携带token，默认optional。
    **约束限制**：
    不涉及
    **取值范围**：
    - optional：不要求携带token。
    - required：要求必须携带token，即IMDS服务禁用v1版本，启用v2版本。
    
    **默认取值**：
    optional
  --spec.extendParam.spotPrice
    optional    string    body    **参数解释**：
    用户愿意为竞价实例每小时支付的最高价格。
    **约束限制**：
    - 仅当billingMode=0且marketType=spot时，该参数设置后生效。
    - 当billingMode=0且marketType=spot时，如果不传递spotPrice，默认使用按需购买的价格作为竞价。
    - spotPrice需要小于等于按需价格并大于等于云服务器市场价格。
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.systemReservedCpu
    optional    integer    body    **参数解释**：
    节点CPU预留，系统组件预留值。单位为mcore。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
    **约束限制**：
    kubeReservedCpu，systemReservedCpu之和小于节点池中节点最小CPU规格的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.systemReservedMem
    optional    integer    body    节点内存预留，系统组件预留值。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
  --spec.extendParam.systemReservedPid
    optional    integer    body    **参数解释**：
    节点PID预留，系统组件预留值。目的是为OS系统守护进程（如 sshd、udev 等）预留指定数量的进程ID。
    **约束限制**：
    kubeReservedPid，systemReservedPid之和小于linux PID数量上限的50%。[不同OS的kernel.pid_max可能并不相同，具体请参见[修改节点进程 ID数量上限kernel.pid_max](https://support.huaweicloud.com/usermanual-cce/cce_10_0401.html#section1)](tag:hws)
    **取值范围**：
    [0,2097152] 注：CCE仅校验kernel.pid_max为4194304的场景，2022年1月30日及之前创建的节点和部分OS的kernel.pid_max会有所不同，若您更新过kernel.pid_max也需要保证kubeReservedPid，systemReservedPid之和小于linux PID数量上限。
    **默认取值**：
    不涉及
  --spec.extendParam.systemReservedStorage
    optional    integer    body    **参数解释**：
    节点临时存储空间预留，系统组件预留值。目的是为OS系统守护进程（如 sshd、udev 等）预留临时存储。单位为Gi。
    **约束限制**：
    kubeReservedStorage，systemReservedStorage之和小于容器组件所使用硬盘空间的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.faultDomain
    optional    string    body    云服务器故障域，将节点创建在指定故障域下。
    
    >必须同时指定故障域策略的云服务器ID，且需要开启故障域特性开关
  --spec.hostnameConfig.type
    optional    string    body    K8S节点名称配置类型, 默认为“privateIp”。
    
    -  privateIp: 将节点私有IP作为K8S节点名称
    -  cceNodeName: 将CCE节点名称作为K8S节点名称
    
    > - 配置为cceNodeName的节点, 其节点名称、K8S节点名称以及虚机名称相同。节点名称不支持修改, 并且在ECS侧修改了虚机名称，同步云服务器时，不会将修改后的虚机名称同步到节点。
    > - 配置为cceNodeName的节点，为了避免K8S节点名称冲突，系统会自动在节点名称后添加后缀，后缀的格式为中划线(-)+五位随机字符，随机字符的取值为[a-z0-9]。
  --spec.initializedConditions.[N]
    optional    array<string>    body    自定义初始化标记。
    
    CCE节点在初始化完成之前，会打上初始化未完成污点（node.cloudprovider.kubernetes.io/uninitialized）防止pod调度到节点上。
    
    cce支持自定义初始化标记，在接收到initializedConditions参数后，会将参数值转换成节点标签，随节点下发，例如：cloudprovider.openvessel.io/inject-initialized-conditions=CCEInitial_CustomedInitial。
    
    当节点上设置了此标签，会轮询节点的status.Conditions，查看conditions的type是否存在标记名，如CCEInitial、CustomedInitial标记，如果存在所有传入的标记，且状态为True，认为节点初始化完成，则移除初始化污点。
    
    - 必须以字母、数字组成，长度范围1-20位。
    - 标记数量不超过2个
  --spec.isStatic
    optional    boolean    body    节点来源是否为纳管节点
  --spec.k8sTags.{*}
    optional    string    body    格式为key/value键值对。键值对个数不超过20条。
    - Key：必须以字母或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符；另外可以使用DNS子域作为前缀，例如example.com/my-key，DNS子域最长253个字符。
    - Value：可以为空或者非空字符串，非空字符串必须以字符或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    字段使用场景：在节点创建场景下，支持指定初始值，查询时不返回该字段；在节点池场景下，创建节点池时节点模板参数中支持指定初始值，查询时支持返回该字段；在其余场景下，查询时都不会返回该字段。
    
    
    示例：
    ```
    "k8sTags": {
      "key": "value"
    }
    ```
  --spec.login.removeSSHKey
    optional    boolean    body    **参数解释**：
    更新节点池时，移除当前节点池密钥对方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置sshKey
    **取值范围**：
    不涉及
    **默认取值**：
    false
  --spec.login.removeUserPassword
    optional    boolean    body    **参数解释**：
    更新节点池时，移除当前节点池密码方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置userPassword
    **取值范围**：
    不涉及
    **默认取值**：
    false
  --spec.login.sshKey
    optional    string    body    **参数解释**：
    选择密钥对方式登录时的密钥对名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.login.userPassword.password
    optional    string    body    登录密码，若创建节点通过用户名密码方式，即使用该字段，则响应体中该字段作屏蔽展示。
    密码复杂度要求：
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?~#*）中的三种。
    - 密码不能包含用户名或用户名的逆序。
    创建节点时password字段需要加盐加密，具体方法请参见[创建节点时password字段加盐加密](add-salt.xml)。
  --spec.login.userPassword.username
    optional    string    body    登录帐号，默认为“root”
  --spec.nodeNameTemplate.nodeNamePrefix
    optional    string    body    **参数解释**：
    节点名称前缀。如果用户填写为空串或缺省，则节点名称不会增加前缀。
    **约束限制**：
    仅支持小写字母、数字、连字符（-）和点（.），必须以小写字母开头，并且符合[FRC 1123](https://tools.ietf.org/html/rfc1123)中定义的DNS子域名命名规范。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.nodeNameTemplate.nodeNameSuffix
    optional    string    body    **参数解释**：
    节点名称后缀。如果用户填写为空串或缺省，则节点名称不会增加后缀。
    **约束限制**：
    仅支持小写字母、数字、连字符（-）和点（.），后缀结尾必须为小写字母或者数字，并且符合[FRC 1123](https://tools.ietf.org/html/rfc1123)中定义的DNS子域名命名规范。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.nodeNicSpec.extNics.[N].fixedIps.[N]
    optional    array<string>    body    **参数解释**：
    主网卡的IP将通过fixedIps指定，数量不得大于创建的节点数。
    **约束限制**：
    - fixedIps或ipBlock同时只能指定一个
    - 扩展网卡不支持指定fixedIps
    - 创建节点池场景不支持该配置参数
  --spec.nodeNicSpec.extNics.[N].ipBlock
    optional    string    body    **参数解释**：
    主网卡的IP段的CIDR格式，创建的节点IP将属于该IP段内。
    **约束限制**：
    - fixedIps或ipBlock同时只能指定一个。
    - 创建节点池场景不支持该配置参数
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.nodeNicSpec.extNics.[N].subnetId
    optional    string    body    网卡所在子网的网络ID。主网卡创建时若未指定subnetId,将使用集群子网。若节点池同时配置了subnetList，则节点池扩容子网以subnetList字段为准。扩展网卡创建时必须指定subnetId。
  --spec.nodeNicSpec.extNics.[N].subnetList.[N]
    optional    array<string>    body    网卡所在子网的网络ID列表，支持节点池配置多个子网，最多支持配置20个子网。
  --spec.nodeNicSpec.primaryNic.fixedIps.[N]
    optional    array<string>    body    **参数解释**：
    主网卡的IP将通过fixedIps指定，数量不得大于创建的节点数。
    **约束限制**：
    - fixedIps或ipBlock同时只能指定一个
    - 扩展网卡不支持指定fixedIps
    - 创建节点池场景不支持该配置参数
  --spec.nodeNicSpec.primaryNic.ipBlock
    optional    string    body    **参数解释**：
    主网卡的IP段的CIDR格式，创建的节点IP将属于该IP段内。
    **约束限制**：
    - fixedIps或ipBlock同时只能指定一个。
    - 创建节点池场景不支持该配置参数
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.nodeNicSpec.primaryNic.subnetId
    optional    string    body    网卡所在子网的网络ID。主网卡创建时若未指定subnetId,将使用集群子网。若节点池同时配置了subnetList，则节点池扩容子网以subnetList字段为准。扩展网卡创建时必须指定subnetId。
  --spec.nodeNicSpec.primaryNic.subnetList.[N]
    optional    array<string>    body    网卡所在子网的网络ID列表，支持节点池配置多个子网，最多支持配置20个子网。
  --spec.offloadNode
    optional    boolean    body    是否CCE Turbo集群节点
    >创建节点池添加节点时不支持该参数。
  --spec.os
    optional    string    body    **参数解释**：
    节点的操作系统类型。具体支持的操作系统请参见[节点操作系统说明](node-os.xml)。
    **约束限制**：
    - 若在创建节点时未指定该配置，CCE会根据集群版本自动选择支持的OS版本。
    - 若当前集群版本不支持该OS类型，则会自动替换为当前集群版本支持的同系列OS类型。
    - 若在创建节点时指定了extendParam中的alpha.cce/NodeImageID参数，节点将使用私有镜像，则该参数为非必选参数。
    [- 若在创建节点时指定了extendParam中的securityReinforcementType参数为cybersecurity，节点将开启安全等保加固功能，则节点的操作系统类型必须使用HCE2.0。当用户未配置私有镜像时，该参数必须为“Huawei Cloud EulerOS 2.0”；当用户配置了私有镜像且私有镜像操作系统类型为HCE2.0，则该参数为非必选参数。](tag:hws)
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.partition
    optional    string    body    **参数解释**：
    表示节点所属分区。分区可以选择中心云[或者[边缘小站](https://support.huaweicloud.com/usermanual-cloudpond/ies_02_0401.html)。](tag:hws)[或者[边缘小站](https://support.huaweicloud.com/intl/zh-cn/usermanual-cloudpond/ies_02_0401.html)。](tag:hws_hk)
    **约束限制**：
    仅开启了对分布式云支持的Turbo集群支持指定该字段。
    **取值范围**：
    - center: 中心云
    - 边缘小站的可用区ID
    
    **默认取值**：
    不涉及
  --spec.publicIP.bandwidth.chargemode
    optional    string    body    **参数解释**：
    带宽的计费类型。
    > - 按带宽计费：按公网传输速率（单位为Mbps）计费。当您的带宽利用率高于10%时，建议优先选择按带宽计费。
    > - 按流量计费：只允许在创建按需节点时指定，按公网传输的数据总量（单位为GB）计费。当您的带宽利用率低于10%时，建议优先选择按流量计费。
    
    **约束限制**：
    不涉及
    **取值范围**：
    - 未传该字段，表示按带宽计费。
    - 字段值为空，表示按带宽计费。 
    - 字段值为“bandwidth”，表示按带宽计费。 
    - 字段值为“traffic”，表示按流量计费。 
    - 字段为其它值，会导致创建云服务器失败。
    
    **默认取值**：
    不涉及
  --spec.publicIP.bandwidth.sharetype
    optional    string    body    **参数解释**：
    带宽的共享类型，共享类型枚举：PER，表示独享，目前仅支持独享。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.publicIP.bandwidth.size
    optional    integer    body    **参数解释**：
    带宽大小，取值请参见申请EIP接口中bandwidth.size说明。
    [链接请参见[申请EIP](https://support.huaweicloud.com/api-eip/eip_api_0001.html)。](tag:hws)
    [链接请参见[申请EIP](https://support.huaweicloud.com/intl/zh-cn/api-eip/eip_api_0001.html)。](tag:hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.publicIP.count
    optional    integer    body    **参数解释**：
    要动态创建的弹性IP个数。
    > count参数与eip参数必须同时配置。
    **约束限制**：
    该参数仅给节点使用
  --spec.publicIP.eip.bandwidth.chargemode
    optional    string    body    **参数解释**：
    带宽的计费类型。
    > - 按带宽计费：按公网传输速率（单位为Mbps）计费。当您的带宽利用率高于10%时，建议优先选择按带宽计费。
    > - 按流量计费：只允许在创建按需节点时指定，按公网传输的数据总量（单位为GB）计费。当您的带宽利用率低于10%时，建议优先选择按流量计费。
    
    **约束限制**：
    不涉及
    **取值范围**：
    - 未传该字段，表示按带宽计费。
    - 字段值为空，表示按带宽计费。 
    - 字段值为“bandwidth”，表示按带宽计费。 
    - 字段值为“traffic”，表示按流量计费。 
    - 字段为其它值，会导致创建云服务器失败。
    
    **默认取值**：
    不涉及
  --spec.publicIP.eip.bandwidth.sharetype
    optional    string    body    **参数解释**：
    带宽的共享类型，共享类型枚举：PER，表示独享，目前仅支持独享。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.publicIP.eip.bandwidth.size
    optional    integer    body    **参数解释**：
    带宽大小，取值请参见申请EIP接口中bandwidth.size说明。
    [链接请参见[申请EIP](https://support.huaweicloud.com/api-eip/eip_api_0001.html)。](tag:hws)
    [链接请参见[申请EIP](https://support.huaweicloud.com/intl/zh-cn/api-eip/eip_api_0001.html)。](tag:hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.publicIP.eip.iptype
    optional    string    body    **参数解释**：
    弹性IP类型，取值请参见申请EIP接口中publicip.type说明。
    [链接请参见[申请EIP](https://support.huaweicloud.com/api-eip/eip_api_0001.html)。](tag:hws)
    [链接请参见[申请EIP](https://support.huaweicloud.com/intl/zh-cn/api-eip/eip_api_0001.html)。](tag:hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.publicIP.ids.[N]
    optional    array<string>    body    **参数解释**：
    已有的弹性IP的ID列表。数量不得大于待创建节点数
    > 若已配置ids参数，则无需配置count和eip参数
    **约束限制**：
    该参数仅给节点使用
  --spec.publicIP.iptype
    optional    string    body    **参数解释**：
    弹性IP类型，取值请参见申请EIP接口中publicip.type说明。
    [链接请参见[申请EIP](https://support.huaweicloud.com/api-eip/eip_api_0001.html)](tag:hws)
    [链接请参见[申请EIP](https://support.huaweicloud.com/intl/zh-cn/api-eip/eip_api_0001.html)](tag:hws_hk)
    **约束限制**：
    该参数仅给节点池使用
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.rootVolume.cluster_id
    optional    string    body    云服务器系统盘对应的存储池的ID。仅用作专属云集群，专属分布式存储DSS的存储池ID，即dssPoolID。
    
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws)
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/intl/zh-cn/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws_hk)
  --spec.rootVolume.cluster_type
    optional    string    body    云服务器系统盘对应的磁盘存储类型。仅用作专属云集群，固定取值为dss。
  --spec.rootVolume.extendParam.{*}
    optional    object    body    **参数解释**：
    磁盘扩展参数，取值请参见创建云服务器中“extendparam”参数的描述。
    [链接请参见[创建磁盘的extendparam字段数据结构说明](https://support.huaweicloud.com/api-ecs/zh-cn_topic_0167957246.html#section8)。](tag:hws)
    [链接请参见[创建磁盘的extendparam字段数据结构说明](https://support.huaweicloud.com/intl/zh-cn/api-ecs/zh-cn_topic_0167957246.html#section8)。](tag:hws_hk)
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.rootVolume.hw:passthrough
    optional    boolean    body    - 使用SDI规格创建虚拟机时请关注该参数，如果该参数值为true，说明创建的为SCSI类型的卷
    - 节点池类型为ElasticBMS时，此参数必须填写为true
    - 如存在节点规格涉及本地盘并同时使用云硬盘场景时，请设置磁盘初始化配置管理参数，参见[节点磁盘挂载](node_storage_example.xml)。
  --spec.rootVolume.iops
    optional    integer    body    给云硬盘配置iops，购买GPSSD2、ESSD2类型的云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2、ESSD2类型的iops大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  --spec.rootVolume.metadata.__system__cmkid
    optional    string    body    用户主密钥ID，是metadata中的表示加密功能的字段，与__system__encrypted配合使用。
  --spec.rootVolume.metadata.__system__encrypted
    optional    string    body    表示云硬盘加密功能的字段，'0'代表不加密，'1'代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  --spec.rootVolume.throughput
    optional    integer    body    给云硬盘配置吞吐量，单位是MiB/s，购买GPSSD2类型云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2类型的吞吐量大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  --spec.runtime.name
    optional    string    body    容器运行时，默认场景：
    - v1.25以下集群：默认为"docker"
    - v1.25及以上集群，随操作系统变化，默认的容器运行时不同：操作系统为EulerOS 2.5[、EulerOS 2.8](tag:hws,hws_hk)的节点默认为"docker"，其余操作系统的节点默认为"containerd"
  --spec.runtime.runtimeClass
    optional    string    body    **参数解释**：
    容器运行时子类别。
    **约束限制**：
    仅CCE Turbo集群下弹性云服务器-物理机类型节点且上级运行时为containerd场景支持使用安全运行时。
    **取值范围**：
    - runc: 普通运行时。
    - kata: 安全运行时，需配套c6、c7系列弹性云服务器-物理机，支持的操作系统为EulerOS 2.10。
    - kuasar-vmm: 安全运行时v2，支持kc2、ki2、c7、ac8h系列弹性服务器-物理机，配套操作系统为HCE 2.0，集群版本需为v1.28.15-r70、v1.29.15-r30、v1.30.14-r30、v1.31.10-r30、v1.32.6-r30、v1.33.5-r20或以上版本。
    
    **默认取值**：
    runc
  --spec.serverEnterpriseProjectID
    optional    string    body    服务器企业项目ID。CCE服务不实现EPS相关特性，该字段仅用于同步服务器企业项目ID。
    创建节点/节点池场景：可指定已存在企业项目，当取值为空时，该字段继承集群企业项目属性。
    更新节点池场景：配置修改后仅会对新增节点的服务器生效，存量节点需前往EPS界面迁移。
    如果更新时不指定值，不会更新该字段。
    当该字段为空时，返回集群企业项目。
  --spec.storage.storageGroups.[N].cceManaged
    optional    boolean    body    k8s及runtime所属存储空间。有且仅有一个group被设置为true，不填默认false。
  --spec.storage.storageGroups.[N].name
    optional    string    body    storageGroups的名字，作为虚拟存储组的名字，因此各个group名字不能重复。
    > - 当cceManaged=ture时，name必须为：vgpass。
    > - 当数据盘作为临时存储卷时：name必须为：vg-everest-localvolume-ephemeral。
    > - 当数据盘作为持久存储卷时：name必须为：vg-everest-localvolume-persistent。
  --spec.storage.storageGroups.[N].selectorNames.[N]
    optional    array<string>    body    **参数解释**：
    对应storageSelectors中的name，一个group可选择多个selector；但一个selector只能被一个group选择。
    **约束限制**：
    系统组件无法分别存储于系统盘与数据盘中，因此选择selector的type为system时，group只能选择一个selector。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.lvType
    optional    string    body    LVM写入模式：linear、striped。linear：线性模式；striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  --spec.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.path
    optional    string    body    磁盘挂载路径。仅在用户配置中生效。支持包含：数字、大小写字母、点、中划线、下划线的绝对路径。
  --spec.storage.storageGroups.[N].virtualSpaces.[N].name
    optional    string    body    virtualSpace的名称，当前仅支持四种类型：share、kubernetes、runtime、user。
    - share：共享磁盘空间配置(取消runtime和kubernetes分区)，需配置lvmConfig；
    - kubernetes：k8s空间配置，需配置lvmConfig；
    - runtime：运行时空间配置，需配置runtimeConfig；
    - user：用户空间配置，需配置lvmConfig
  --spec.storage.storageGroups.[N].virtualSpaces.[N].runtimeConfig.lvType
    optional    string    body    LVM写入模式：linear、striped。linear：线性模式；striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  --spec.storage.storageGroups.[N].virtualSpaces.[N].size
    optional    string    body    **参数解释**：
    virtualSpace的大小，仅支持整数百分比。例如：90%。
    **约束限制**：
    - 同一StorageGroup内所有VirtualSpace的size之和≤100%
    - 单个VirtualSpace的size必须≥1%且≤100%
    **取值范围**：
    1% ~ 100%
    **默认取值**：
    不涉及
  --spec.storage.storageSelectors.[N].matchLabels.count
    optional    string    body    磁盘选择个数，不填则选择所有此类磁盘。
  --spec.storage.storageSelectors.[N].matchLabels.iops
    optional    string    body    匹配的磁盘iops大小，不填则无磁盘iops大小限制。当需要选择GPSSD2或ESSD2类型磁盘时，配置iops来准确选择磁盘。例如：3000.
  --spec.storage.storageSelectors.[N].matchLabels.metadataCmkid
    optional    string    body    加密磁盘的用户主密钥ID，长度为36字节的字符串。
  --spec.storage.storageSelectors.[N].matchLabels.metadataEncrypted
    optional    string    body    磁盘加密标识符，0代表不加密，1代表加密。
  --spec.storage.storageSelectors.[N].matchLabels.size
    optional    string    body    匹配的磁盘大小，不填则无磁盘大小限制。例如：100.
  --spec.storage.storageSelectors.[N].matchLabels.throughput
    optional    string    body    匹配的磁盘吞吐量大小，不填则无磁盘吞吐量大小限制。当需要选择GPSSD2类型磁盘时，配置throughput来准确选择磁盘。例如：125.
  --spec.storage.storageSelectors.[N].matchLabels.volumeType
    optional    string    body    **参数解释**：
    云硬盘类型，目前支持SSD、GPSSD、SAS、ESSD、SATA等，不填则无云硬盘类型限制。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.storage.storageSelectors.[N].name
    optional    string    body    selector的名字，作为storageGroup中selectorNames的索引，因此各个selector间的名字不能重复。
  --spec.storage.storageSelectors.[N].storageType
    optional    string    body    存储类型，当前仅支持evs（云硬盘）或local（本地盘）；local存储类型不支持磁盘选择，所有本地盘将被组成一个VG，因此也仅允许只有一个local类型的storageSelector。
  --spec.taints.[N].effect
    optional    string    body    **参数解释**：
    K8s污点的作用效果。
    **约束限制**：
    不涉及
    **取值范围**：
    只可选NoSchedule，PreferNoSchedule或NoExecute。
    **默认取值**：
    不涉及
  --spec.taints.[N].key
    optional    string    body    **参数解释**：
    K8s污点的键。
    **约束限制**：
    必须以字母或数字开头和结尾，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.taints.[N].value
    optional    string    body    **参数解释**：
    K8s污点的值。
    **约束限制**：
    必须以字母或数字开头和结尾，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.userTags.[N].key
    optional    string    body    云服务器标签的键。不得以"CCE-"或"__type_baremetal"开头
  --spec.userTags.[N].value
    optional    string    body    云服务器标签的值
  --spec.waitPostInstallFinish
    optional    boolean    body    **参数解释：**
    该参数用于控制创建节点时 **post-install脚本执行完成前允许节点调度** 行为。当该参数未设置或者为false时，在kubernetes节点就绪时，容器即可被调度到可用节点。当该参数为true时，在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    - false：在kubernetes节点就绪时，容器即可被调度到可用节点。          
    - true：在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    
    **默认取值：**
    false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCE CreateNode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreateNode/v3 --skeleton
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
      "labels": {
        "{*}": "value"
      },
      "name": "string",
      "ownerReferences": {
        "hyperNodeID": "string",
        "hyperNodeName": "string",
        "nodepoolID": "string",
        "nodepoolName": "string"
      },
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "az": "string",
      "billingMode": 0,
      "count": 0,
      "dataVolumes": [
        {
          "cluster_id": "string",
          "cluster_type": "string",
          "extendParam": {
            "{*}": "value"
          },
          "hw:passthrough": true,
          "iops": 0,
          "metadata": {
            "__system__cmkid": "string",
            "__system__encrypted": "string"
          },
          "size": 0,
          "throughput": 0,
          "volumetype": "string"
        }
      ],
      "dedicatedHostId": "string",
      "ecsGroupId": "string",
      "extendParam": {
        "DockerLVMConfigOverride": "string",
        "agency_name": "string",
        "alpha": {
          "cce/NodeImageID": "string",
          "cce/postInstall": "string",
          "cce/preInstall": "string"
        },
        "chargingMode": 0,
        "containerBaseSize": 0,
        "dockerBaseSize": 0,
        "ecs:performancetype": "string",
        "init-node-password": "******",
        "isAutoPay": "string",
        "isAutoRenew": "string",
        "kubeReservedCpu": 0,
        "kubeReservedMem": 0,
        "kubeReservedPid": 0,
        "kubeReservedStorage": 0,
        "marketType": "spot",
        "maxPods": 0,
        "nicMultiqueue": "string",
        "nicThreshold": "string",
        "offloadNode": "string",
        "orderID": "string",
        "periodNum": 0,
        "periodType": "string",
        "productID": "string",
        "publicKey": "string",
        "securityReinforcementType": "null",
        "serverMetadataHttpTokens": "string",
        "spotPrice": "0.25",
        "systemReservedCpu": 0,
        "systemReservedMem": 0,
        "systemReservedPid": 0,
        "systemReservedStorage": 0
      },
      "faultDomain": "FD1",
      "flavor": "string",
      "hostnameConfig": {
        "type": "privateIp"
      },
      "initializedConditions": [
        {}
      ],
      "isStatic": true,
      "k8sTags": {
        "{*}": "value"
      },
      "login": {
        "removeSSHKey": true,
        "removeUserPassword": true,
        "sshKey": "string",
        "userPassword": {
          "password": "string",
          "username": "string"
        }
      },
      "nodeNameTemplate": {
        "nodeNamePrefix": "prefix",
        "nodeNameSuffix": "suffix"
      },
      "nodeNicSpec": {
        "extNics": [
          {
            "fixedIps": [
              {}
            ],
            "ipBlock": "string",
            "subnetId": "ca964acf-8468-4735-8229-97940ef6c881",
            "subnetList": [
              {}
            ]
          }
        ],
        "primaryNic": {
          "fixedIps": [
            {}
          ],
          "ipBlock": "string",
          "subnetId": "ca964acf-8468-4735-8229-97940ef6c881",
          "subnetList": [
            {}
          ]
        }
      },
      "offloadNode": true,
      "os": "string",
      "partition": "string",
      "publicIP": {
        "bandwidth": {
          "chargemode": "string",
          "sharetype": "string",
          "size": 0
        },
        "count": 0,
        "eip": {
          "bandwidth": {
            "chargemode": "string",
            "sharetype": "string",
            "size": 0
          },
          "iptype": "string"
        },
        "ids": [
          {}
        ],
        "iptype": "string"
      },
      "rootVolume": {
        "cluster_id": "string",
        "cluster_type": "string",
        "extendParam": {
          "{*}": "value"
        },
        "hw:passthrough": true,
        "iops": 0,
        "metadata": {
          "__system__cmkid": "string",
          "__system__encrypted": "string"
        },
        "size": 0,
        "throughput": 0,
        "volumetype": "string"
      },
      "runtime": {
        "name": "docker",
        "runtimeClass": "runc"
      },
      "serverEnterpriseProjectID": "string",
      "storage": {
        "storageGroups": [
          {
            "cceManaged": true,
            "name": "string",
            "selectorNames": [
              {}
            ],
            "virtualSpaces": [
              {
                "lvmConfig": {
                  "lvType": "string",
                  "path": "string"
                },
                "name": "string",
                "runtimeConfig": {
                  "lvType": "string"
                },
                "size": "string"
              }
            ]
          }
        ],
        "storageSelectors": [
          {
            "matchLabels": {
              "count": "string",
              "iops": "string",
              "metadataCmkid": "string",
              "metadataEncrypted": "string",
              "size": "string",
              "throughput": "string",
              "volumeType": "string"
            },
            "name": "string",
            "storageType": "string"
          }
        ]
      },
      "taints": [
        {
          "effect": "NoSchedule",
          "key": "string",
          "value": "string"
        }
      ],
      "userTags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "waitPostInstallFinish": true
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "nodepoolScaleUp": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCE CreateNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  kind
    string    **参数解释**：
    API类型
    **约束限制**：
    该值不可修改
    **取值范围**：
    不涉及
    **默认取值**：
    Node
  apiVersion
    string    **参数解释**：
    API类型
    **约束限制**：
    该值不可修改
    **取值范围**：
    不涉及
    **默认取值**：
    Node
  metadata.name
    string    **参数解释**：
    节点名称
    **约束限制**：
    - 命名规则：以小写字母开头，由小写字母、数字、中划线(-)、点(.)组成，长度范围1-56位，且不能以中划线(-)结尾。
    - 若name未指定或指定为空字符串，则按照默认规则生成节点名称。默认规则为：“集群名称-随机字符串”，若集群名称过长，则只取前36个字符。
    - 若节点数量(count)大于1时，则按照默认规则会在用户输入的节点名称末尾添加随机字符串。默认规则为：“用户输入名称-随机字符串”，若用户输入的节点名称长度范围超过50位时，系统截取前50位，并在末尾添加随机字符串。
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.uid
    string    **参数解释**：
    节点ID，资源唯一标识。
    **约束限制**：
    创建成功后自动生成，填写无效
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.labels.{*}
    string    **参数解释**：
    CCE自有节点标签，非Kubernetes原生labels。
    > 标签可用于选择对象并查找满足某些条件的对象集合，格式为key/value键值对。
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
    
    示例：
    
    ```
    "labels": {
      "key" : "value"
    }
    ```
  metadata.annotations.{*}
    string    **参数解释**：
    CCE自有节点注解，非Kubernetes原生annotations，格式为key/value键值对。
    > Annotations不用于标识和选择对象。Annotations中的元数据可以是small或large，structured或unstructured，并且可以包括标签不允许使用的字符。
    
    **约束限制**：
    仅用于查询，不支持请求时传入，填写无效。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
    
    示例：
    ```
    "annotations": {
      "key1" : "value1",
      "key2" : "value2"
    }
    ```
  metadata.creationTimestamp
    string    **参数解释**：
    节点创建时间。
    **约束限制**：
    创建成功后自动生成，填写无效。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.updateTimestamp
    string    **参数解释**：
    节点更新时间。
    **约束限制**：
    创建成功后自动生成，填写无效。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.ownerReferences.nodepoolName
    string    **参数解释**：
    节点池名称
    **约束限制**：
    创建成功后自动生成，填写无效。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.ownerReferences.nodepoolID
    string    **参数解释**：
    节点池ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    创建成功后自动生成，填写无效。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.ownerReferences.hyperNodeName
    string    **参数解释**：
    超节点名称。如果节点不属于超节点，此字段不展示。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.ownerReferences.hyperNodeID
    string    **参数解释**：
    超节点ID。如果节点不属于超节点，此字段不展示。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.flavor
    string    节点的规格，CCE支持的节点规格请参考[节点规格说明](https://support.huaweicloud.com/api-cce/cce_02_0368.html)获取。
  spec.az
    string    待创建节点所在的可用区，需要指定可用区（AZ）的名称，不填或者填random选择随机可用区。
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/endpoint?CCE)](tag:hws)
    [CCE支持的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/intl/zh-cn/endpoint?CCE)](tag:hws_hk)
  spec.os
    string    **参数解释**：
    节点的操作系统类型。具体支持的操作系统请参见[节点操作系统说明](node-os.xml)。
    **约束限制**：
    - 若在创建节点时未指定该配置，CCE会根据集群版本自动选择支持的OS版本。
    - 若当前集群版本不支持该OS类型，则会自动替换为当前集群版本支持的同系列OS类型。
    - 若在创建节点时指定了extendParam中的alpha.cce/NodeImageID参数，节点将使用私有镜像，则该参数为非必选参数。
    [- 若在创建节点时指定了extendParam中的securityReinforcementType参数为cybersecurity，节点将开启安全等保加固功能，则节点的操作系统类型必须使用HCE2.0。当用户未配置私有镜像时，该参数必须为“Huawei Cloud EulerOS 2.0”；当用户配置了私有镜像且私有镜像操作系统类型为HCE2.0，则该参数为非必选参数。](tag:hws)
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.login.sshKey
    string    **参数解释**：
    选择密钥对方式登录时的密钥对名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.login.userPassword.username
    string    登录帐号，默认为“root”
  spec.login.userPassword.password
    string    登录密码，若创建节点通过用户名密码方式，即使用该字段，则响应体中该字段作屏蔽展示。
    密码复杂度要求：
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?~#*）中的三种。
    - 密码不能包含用户名或用户名的逆序。
    创建节点时password字段需要加盐加密，具体方法请参见[创建节点时password字段加盐加密](add-salt.xml)。
  spec.login.removeUserPassword
    boolean    **参数解释**：
    更新节点池时，移除当前节点池密码方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置userPassword
    **取值范围**：
    不涉及
    **默认取值**：
    false
  spec.login.removeSSHKey
    boolean    **参数解释**：
    更新节点池时，移除当前节点池密钥对方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置sshKey
    **取值范围**：
    不涉及
    **默认取值**：
    false
  spec.rootVolume.size
    integer    **参数解释**：
    磁盘大小，单位为GiB。
    **约束限制**：
    不涉及
    **取值范围**：
    - 系统盘取值范围：40~1024
    [- 数据盘取值范围：100~32768](tag:sbc,hk_sbc,ctc,cmcc,g42,tm,hk_tm,hk_g42,hcso)
    [- 第一块数据盘取值范围：20~32768(当缺省磁盘初始化配置管理参数storage时，数据盘取值范围：100-32768)](tag:hws,hws_hk)
    [- 第一块数据盘取值范围：100~32768](tag:hcs)
    [- 其他数据盘取值范围：10~32768(当缺省磁盘初始化配置管理参数storage时，数据盘取值范围：100-32768)](tag:hws,hws_hk,hcs)
    [> 从v1.28版本集群开始，系统盘取值范围支持20~1024GiB](tag:hws,hws_hk)
    
    **默认取值**：
    不涉及
  spec.rootVolume.volumetype
    string    磁盘类型，取值请参见创建云服务器 中“root_volume字段数据结构说明”。
    
    - SAS：高IO，是指由SAS存储提供资源的磁盘类型。
    - SSD：超高IO，是指由SSD存储提供资源的磁盘类型。
    - SATA：普通IO，是指由SATA存储提供资源的磁盘类型。EVS已下线SATA磁盘，仅存量节点有此类型的磁盘。
    [- ESSD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- GPSDD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- ESSD2：极速型SSD V2云硬盘，是指由极速型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [- GPSSD2：通用型SSD V2云硬盘，是指由通用型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [> 了解不同磁盘类型的详细信息，链接请参见[创建云服务器](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。](tag:hws)
  spec.rootVolume.iops
    integer    给云硬盘配置iops，购买GPSSD2、ESSD2类型的云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2、ESSD2类型的iops大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  spec.rootVolume.throughput
    integer    给云硬盘配置吞吐量，单位是MiB/s，购买GPSSD2类型云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2类型的吞吐量大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  spec.rootVolume.extendParam.{*}
    object    **参数解释**：
    磁盘扩展参数，取值请参见创建云服务器中“extendparam”参数的描述。
    [链接请参见[创建磁盘的extendparam字段数据结构说明](https://support.huaweicloud.com/api-ecs/zh-cn_topic_0167957246.html#section8)。](tag:hws)
    [链接请参见[创建磁盘的extendparam字段数据结构说明](https://support.huaweicloud.com/intl/zh-cn/api-ecs/zh-cn_topic_0167957246.html#section8)。](tag:hws_hk)
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.rootVolume.cluster_id
    string    云服务器系统盘对应的存储池的ID。仅用作专属云集群，专属分布式存储DSS的存储池ID，即dssPoolID。
    
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws)
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/intl/zh-cn/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws_hk)
  spec.rootVolume.cluster_type
    string    云服务器系统盘对应的磁盘存储类型。仅用作专属云集群，固定取值为dss。
  spec.rootVolume.hw:passthrough
    boolean    - 使用SDI规格创建虚拟机时请关注该参数，如果该参数值为true，说明创建的为SCSI类型的卷
    - 节点池类型为ElasticBMS时，此参数必须填写为true
    - 如存在节点规格涉及本地盘并同时使用云硬盘场景时，请设置磁盘初始化配置管理参数，参见[节点磁盘挂载](node_storage_example.xml)。
  spec.rootVolume.metadata.__system__encrypted
    string    表示云硬盘加密功能的字段，'0'代表不加密，'1'代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  spec.rootVolume.metadata.__system__cmkid
    string    用户主密钥ID，是metadata中的表示加密功能的字段，与__system__encrypted配合使用。
  spec.dataVolumes.[N].size
    integer    **参数解释**：
    磁盘大小，单位为GiB。
    **约束限制**：
    不涉及
    **取值范围**：
    - 系统盘取值范围：40~1024
    [- 数据盘取值范围：100~32768](tag:sbc,hk_sbc,ctc,cmcc,g42,tm,hk_tm,hk_g42,hcso)
    [- 第一块数据盘取值范围：20~32768(当缺省磁盘初始化配置管理参数storage时，数据盘取值范围：100-32768)](tag:hws,hws_hk)
    [- 第一块数据盘取值范围：100~32768](tag:hcs)
    [- 其他数据盘取值范围：10~32768(当缺省磁盘初始化配置管理参数storage时，数据盘取值范围：100-32768)](tag:hws,hws_hk,hcs)
    [> 从v1.28版本集群开始，系统盘取值范围支持20~1024GiB](tag:hws,hws_hk)
    
    **默认取值**：
    不涉及
  spec.dataVolumes.[N].volumetype
    string    磁盘类型，取值请参见创建云服务器 中“root_volume字段数据结构说明”。
    
    - SAS：高IO，是指由SAS存储提供资源的磁盘类型。
    - SSD：超高IO，是指由SSD存储提供资源的磁盘类型。
    - SATA：普通IO，是指由SATA存储提供资源的磁盘类型。EVS已下线SATA磁盘，仅存量节点有此类型的磁盘。
    [- ESSD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- GPSDD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- ESSD2：极速型SSD V2云硬盘，是指由极速型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [- GPSSD2：通用型SSD V2云硬盘，是指由通用型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [> 了解不同磁盘类型的详细信息，链接请参见[创建云服务器](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。](tag:hws)
  spec.dataVolumes.[N].iops
    integer    给云硬盘配置iops，购买GPSSD2、ESSD2类型的云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2、ESSD2类型的iops大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  spec.dataVolumes.[N].throughput
    integer    给云硬盘配置吞吐量，单位是MiB/s，购买GPSSD2类型云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2类型的吞吐量大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  spec.dataVolumes.[N].extendParam.{*}
    object    **参数解释**：
    磁盘扩展参数，取值请参见创建云服务器中“extendparam”参数的描述。
    [链接请参见[创建磁盘的extendparam字段数据结构说明](https://support.huaweicloud.com/api-ecs/zh-cn_topic_0167957246.html#section8)。](tag:hws)
    [链接请参见[创建磁盘的extendparam字段数据结构说明](https://support.huaweicloud.com/intl/zh-cn/api-ecs/zh-cn_topic_0167957246.html#section8)。](tag:hws_hk)
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.dataVolumes.[N].cluster_id
    string    云服务器系统盘对应的存储池的ID。仅用作专属云集群，专属分布式存储DSS的存储池ID，即dssPoolID。
    
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws)
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/intl/zh-cn/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws_hk)
  spec.dataVolumes.[N].cluster_type
    string    云服务器系统盘对应的磁盘存储类型。仅用作专属云集群，固定取值为dss。
  spec.dataVolumes.[N].hw:passthrough
    boolean    - 使用SDI规格创建虚拟机时请关注该参数，如果该参数值为true，说明创建的为SCSI类型的卷
    - 节点池类型为ElasticBMS时，此参数必须填写为true
    - 如存在节点规格涉及本地盘并同时使用云硬盘场景时，请设置磁盘初始化配置管理参数，参见[节点磁盘挂载](node_storage_example.xml)。
  spec.dataVolumes.[N].metadata.__system__encrypted
    string    表示云硬盘加密功能的字段，'0'代表不加密，'1'代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  spec.dataVolumes.[N].metadata.__system__cmkid
    string    用户主密钥ID，是metadata中的表示加密功能的字段，与__system__encrypted配合使用。
  spec.storage.storageSelectors.[N].name
    string    selector的名字，作为storageGroup中selectorNames的索引，因此各个selector间的名字不能重复。
  spec.storage.storageSelectors.[N].storageType
    string    存储类型，当前仅支持evs（云硬盘）或local（本地盘）；local存储类型不支持磁盘选择，所有本地盘将被组成一个VG，因此也仅允许只有一个local类型的storageSelector。
  spec.storage.storageSelectors.[N].matchLabels.size
    string    匹配的磁盘大小，不填则无磁盘大小限制。例如：100.
  spec.storage.storageSelectors.[N].matchLabels.volumeType
    string    **参数解释**：
    云硬盘类型，目前支持SSD、GPSSD、SAS、ESSD、SATA等，不填则无云硬盘类型限制。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.storage.storageSelectors.[N].matchLabels.iops
    string    匹配的磁盘iops大小，不填则无磁盘iops大小限制。当需要选择GPSSD2或ESSD2类型磁盘时，配置iops来准确选择磁盘。例如：3000.
  spec.storage.storageSelectors.[N].matchLabels.throughput
    string    匹配的磁盘吞吐量大小，不填则无磁盘吞吐量大小限制。当需要选择GPSSD2类型磁盘时，配置throughput来准确选择磁盘。例如：125.
  spec.storage.storageSelectors.[N].matchLabels.metadataEncrypted
    string    磁盘加密标识符，0代表不加密，1代表加密。
  spec.storage.storageSelectors.[N].matchLabels.metadataCmkid
    string    加密磁盘的用户主密钥ID，长度为36字节的字符串。
  spec.storage.storageSelectors.[N].matchLabels.count
    string    磁盘选择个数，不填则选择所有此类磁盘。
  spec.storage.storageGroups.[N].name
    string    storageGroups的名字，作为虚拟存储组的名字，因此各个group名字不能重复。
    > - 当cceManaged=ture时，name必须为：vgpass。
    > - 当数据盘作为临时存储卷时：name必须为：vg-everest-localvolume-ephemeral。
    > - 当数据盘作为持久存储卷时：name必须为：vg-everest-localvolume-persistent。
  spec.storage.storageGroups.[N].cceManaged
    boolean    k8s及runtime所属存储空间。有且仅有一个group被设置为true，不填默认false。
  spec.storage.storageGroups.[N].selectorNames.[N]
    array<string>    **参数解释**：
    对应storageSelectors中的name，一个group可选择多个selector；但一个selector只能被一个group选择。
    **约束限制**：
    系统组件无法分别存储于系统盘与数据盘中，因此选择selector的type为system时，group只能选择一个selector。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.storage.storageGroups.[N].virtualSpaces.[N].name
    string    virtualSpace的名称，当前仅支持四种类型：share、kubernetes、runtime、user。
    - share：共享磁盘空间配置(取消runtime和kubernetes分区)，需配置lvmConfig；
    - kubernetes：k8s空间配置，需配置lvmConfig；
    - runtime：运行时空间配置，需配置runtimeConfig；
    - user：用户空间配置，需配置lvmConfig
  spec.storage.storageGroups.[N].virtualSpaces.[N].size
    string    **参数解释**：
    virtualSpace的大小，仅支持整数百分比。例如：90%。
    **约束限制**：
    - 同一StorageGroup内所有VirtualSpace的size之和≤100%
    - 单个VirtualSpace的size必须≥1%且≤100%
    **取值范围**：
    1% ~ 100%
    **默认取值**：
    不涉及
  spec.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.lvType
    string    LVM写入模式：linear、striped。linear：线性模式；striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  spec.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.path
    string    磁盘挂载路径。仅在用户配置中生效。支持包含：数字、大小写字母、点、中划线、下划线的绝对路径。
  spec.storage.storageGroups.[N].virtualSpaces.[N].runtimeConfig.lvType
    string    LVM写入模式：linear、striped。linear：线性模式；striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  spec.publicIP.ids.[N]
    array<string>    **参数解释**：
    已有的弹性IP的ID列表。数量不得大于待创建节点数
    > 若已配置ids参数，则无需配置count和eip参数
    **约束限制**：
    该参数仅给节点使用
  spec.publicIP.count
    integer    **参数解释**：
    要动态创建的弹性IP个数。
    > count参数与eip参数必须同时配置。
    **约束限制**：
    该参数仅给节点使用
  spec.publicIP.eip.iptype
    string    **参数解释**：
    弹性IP类型，取值请参见申请EIP接口中publicip.type说明。
    [链接请参见[申请EIP](https://support.huaweicloud.com/api-eip/eip_api_0001.html)。](tag:hws)
    [链接请参见[申请EIP](https://support.huaweicloud.com/intl/zh-cn/api-eip/eip_api_0001.html)。](tag:hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.publicIP.eip.bandwidth.chargemode
    string    **参数解释**：
    带宽的计费类型。
    > - 按带宽计费：按公网传输速率（单位为Mbps）计费。当您的带宽利用率高于10%时，建议优先选择按带宽计费。
    > - 按流量计费：只允许在创建按需节点时指定，按公网传输的数据总量（单位为GB）计费。当您的带宽利用率低于10%时，建议优先选择按流量计费。
    
    **约束限制**：
    不涉及
    **取值范围**：
    - 未传该字段，表示按带宽计费。
    - 字段值为空，表示按带宽计费。 
    - 字段值为“bandwidth”，表示按带宽计费。 
    - 字段值为“traffic”，表示按流量计费。 
    - 字段为其它值，会导致创建云服务器失败。
    
    **默认取值**：
    不涉及
  spec.publicIP.eip.bandwidth.size
    integer    **参数解释**：
    带宽大小，取值请参见申请EIP接口中bandwidth.size说明。
    [链接请参见[申请EIP](https://support.huaweicloud.com/api-eip/eip_api_0001.html)。](tag:hws)
    [链接请参见[申请EIP](https://support.huaweicloud.com/intl/zh-cn/api-eip/eip_api_0001.html)。](tag:hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.publicIP.eip.bandwidth.sharetype
    string    **参数解释**：
    带宽的共享类型，共享类型枚举：PER，表示独享，目前仅支持独享。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.publicIP.iptype
    string    **参数解释**：
    弹性IP类型，取值请参见申请EIP接口中publicip.type说明。
    [链接请参见[申请EIP](https://support.huaweicloud.com/api-eip/eip_api_0001.html)](tag:hws)
    [链接请参见[申请EIP](https://support.huaweicloud.com/intl/zh-cn/api-eip/eip_api_0001.html)](tag:hws_hk)
    **约束限制**：
    该参数仅给节点池使用
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.publicIP.bandwidth.chargemode
    string    **参数解释**：
    带宽的计费类型。
    > - 按带宽计费：按公网传输速率（单位为Mbps）计费。当您的带宽利用率高于10%时，建议优先选择按带宽计费。
    > - 按流量计费：只允许在创建按需节点时指定，按公网传输的数据总量（单位为GB）计费。当您的带宽利用率低于10%时，建议优先选择按流量计费。
    
    **约束限制**：
    不涉及
    **取值范围**：
    - 未传该字段，表示按带宽计费。
    - 字段值为空，表示按带宽计费。 
    - 字段值为“bandwidth”，表示按带宽计费。 
    - 字段值为“traffic”，表示按流量计费。 
    - 字段为其它值，会导致创建云服务器失败。
    
    **默认取值**：
    不涉及
  spec.publicIP.bandwidth.size
    integer    **参数解释**：
    带宽大小，取值请参见申请EIP接口中bandwidth.size说明。
    [链接请参见[申请EIP](https://support.huaweicloud.com/api-eip/eip_api_0001.html)。](tag:hws)
    [链接请参见[申请EIP](https://support.huaweicloud.com/intl/zh-cn/api-eip/eip_api_0001.html)。](tag:hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.publicIP.bandwidth.sharetype
    string    **参数解释**：
    带宽的共享类型，共享类型枚举：PER，表示独享，目前仅支持独享。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.nodeNicSpec.primaryNic.subnetId
    string    网卡所在子网的网络ID。主网卡创建时若未指定subnetId,将使用集群子网。若节点池同时配置了subnetList，则节点池扩容子网以subnetList字段为准。扩展网卡创建时必须指定subnetId。
  spec.nodeNicSpec.primaryNic.fixedIps.[N]
    array<string>    **参数解释**：
    主网卡的IP将通过fixedIps指定，数量不得大于创建的节点数。
    **约束限制**：
    - fixedIps或ipBlock同时只能指定一个
    - 扩展网卡不支持指定fixedIps
    - 创建节点池场景不支持该配置参数
  spec.nodeNicSpec.primaryNic.ipBlock
    string    **参数解释**：
    主网卡的IP段的CIDR格式，创建的节点IP将属于该IP段内。
    **约束限制**：
    - fixedIps或ipBlock同时只能指定一个。
    - 创建节点池场景不支持该配置参数
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.nodeNicSpec.primaryNic.subnetList.[N]
    array<string>    网卡所在子网的网络ID列表，支持节点池配置多个子网，最多支持配置20个子网。
  spec.nodeNicSpec.extNics.[N].subnetId
    string    网卡所在子网的网络ID。主网卡创建时若未指定subnetId,将使用集群子网。若节点池同时配置了subnetList，则节点池扩容子网以subnetList字段为准。扩展网卡创建时必须指定subnetId。
  spec.nodeNicSpec.extNics.[N].fixedIps.[N]
    array<string>    **参数解释**：
    主网卡的IP将通过fixedIps指定，数量不得大于创建的节点数。
    **约束限制**：
    - fixedIps或ipBlock同时只能指定一个
    - 扩展网卡不支持指定fixedIps
    - 创建节点池场景不支持该配置参数
  spec.nodeNicSpec.extNics.[N].ipBlock
    string    **参数解释**：
    主网卡的IP段的CIDR格式，创建的节点IP将属于该IP段内。
    **约束限制**：
    - fixedIps或ipBlock同时只能指定一个。
    - 创建节点池场景不支持该配置参数
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.nodeNicSpec.extNics.[N].subnetList.[N]
    array<string>    网卡所在子网的网络ID列表，支持节点池配置多个子网，最多支持配置20个子网。
  spec.count
    integer    **参数解释**：
    批量创建时节点的个数。
    **约束限制**：
    - 作用于节点池时该项可以不填写。
    - 创建、更新节点池场景返回中无该参数。
    - 创建节点时该参数为必填参数
    
    **取值范围**：
    必须为大于等于1，小于等于最大限额的正整数。
    **默认取值**：
    不涉及
  spec.billingMode
    integer    **参数解释**：
    节点的计费模式。
    **约束限制**：
    不涉及
    **取值范围**：
    -  0: 按需付费
    [- 1: 包周期](tag:hws,hws_hk)
    [- 2: 已废弃：自动付费包周期](tag:hws,hws_hk)
    
    **默认取值**：
    0
  spec.taints.[N].key
    string    **参数解释**：
    K8s污点的键。
    **约束限制**：
    必须以字母或数字开头和结尾，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.taints.[N].value
    string    **参数解释**：
    K8s污点的值。
    **约束限制**：
    必须以字母或数字开头和结尾，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.taints.[N].effect
    string    **参数解释**：
    K8s污点的作用效果。
    **约束限制**：
    不涉及
    **取值范围**：
    只可选NoSchedule，PreferNoSchedule或NoExecute。
    **默认取值**：
    不涉及
  spec.waitPostInstallFinish
    boolean    **参数解释：**
    该参数用于控制创建节点时 **post-install脚本执行完成前允许节点调度** 行为。当该参数未设置或者为false时，在kubernetes节点就绪时，容器即可被调度到可用节点。当该参数为true时，在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    - false：在kubernetes节点就绪时，容器即可被调度到可用节点。          
    - true：在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    
    **默认取值：**
    false
  spec.k8sTags.{*}
    string    格式为key/value键值对。键值对个数不超过20条。
    - Key：必须以字母或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符；另外可以使用DNS子域作为前缀，例如example.com/my-key，DNS子域最长253个字符。
    - Value：可以为空或者非空字符串，非空字符串必须以字符或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    字段使用场景：在节点创建场景下，支持指定初始值，查询时不返回该字段；在节点池场景下，创建节点池时节点模板参数中支持指定初始值，查询时支持返回该字段；在其余场景下，查询时都不会返回该字段。
    
    
    示例：
    ```
    "k8sTags": {
      "key": "value"
    }
    ```
  spec.ecsGroupId
    string    **参数解释**：
    云服务器组ID，若指定，将节点创建在该云服务器组下。
    **约束限制**：
    创建、更新节点池时该配置不会生效，若要保持节点池中的节点都在同一个云服务器组内，请在节点池 nodeManagement 字段中配置。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.faultDomain
    string    云服务器故障域，将节点创建在指定故障域下。
    
    >必须同时指定故障域策略的云服务器ID，且需要开启故障域特性开关
  spec.dedicatedHostId
    string    **参数解释**：
    指定DeH主机的ID，将节点调度到自己的DeH上。
    **约束限制**：
    创建节点池添加节点时不支持该参数。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.offloadNode
    boolean    是否CCE Turbo集群节点
    >创建节点池添加节点时不支持该参数。
  spec.isStatic
    boolean    节点来源是否为纳管节点
  spec.userTags.[N].key
    string    云服务器标签的键。不得以"CCE-"或"__type_baremetal"开头
  spec.userTags.[N].value
    string    云服务器标签的值
  spec.runtime.name
    string    容器运行时，默认场景：
    - v1.25以下集群：默认为"docker"
    - v1.25及以上集群，随操作系统变化，默认的容器运行时不同：操作系统为EulerOS 2.5[、EulerOS 2.8](tag:hws,hws_hk)的节点默认为"docker"，其余操作系统的节点默认为"containerd"
  spec.runtime.runtimeClass
    string    **参数解释**：
    容器运行时子类别。
    **约束限制**：
    仅CCE Turbo集群下弹性云服务器-物理机类型节点且上级运行时为containerd场景支持使用安全运行时。
    **取值范围**：
    - runc: 普通运行时。
    - kata: 安全运行时，需配套c6、c7系列弹性云服务器-物理机，支持的操作系统为EulerOS 2.10。
    - kuasar-vmm: 安全运行时v2，支持kc2、ki2、c7、ac8h系列弹性服务器-物理机，配套操作系统为HCE 2.0，集群版本需为v1.28.15-r70、v1.29.15-r30、v1.30.14-r30、v1.31.10-r30、v1.32.6-r30、v1.33.5-r20或以上版本。
    
    **默认取值**：
    runc
  spec.initializedConditions.[N]
    array<string>    自定义初始化标记。
    
    CCE节点在初始化完成之前，会打上初始化未完成污点（node.cloudprovider.kubernetes.io/uninitialized）防止pod调度到节点上。
    
    cce支持自定义初始化标记，在接收到initializedConditions参数后，会将参数值转换成节点标签，随节点下发，例如：cloudprovider.openvessel.io/inject-initialized-conditions=CCEInitial_CustomedInitial。
    
    当节点上设置了此标签，会轮询节点的status.Conditions，查看conditions的type是否存在标记名，如CCEInitial、CustomedInitial标记，如果存在所有传入的标记，且状态为True，认为节点初始化完成，则移除初始化污点。
    
    - 必须以字母、数字组成，长度范围1-20位。
    - 标记数量不超过2个
  spec.extendParam.ecs:performancetype
    string    **参数解释**：
    云服务器规格的分类。响应中会返回此字段。
    **约束限制**：
    不涉及
    **取值范围**：
    请参考ECS API参考手册中“查询规格详情和规格扩展信息列表”接口的ecs:performancetype参数说明，以了解云服务器的规格类型。
      [链接请参见[查询规格详情和规格扩展信息列表](https://support.huaweicloud.com/api-ecs/zh-cn_topic_0020212656.html)](tag:hws)
      [链接请参见[查询规格详情和规格扩展信息列表](https://support.huaweicloud.com/intl/zh-cn/api-ecs/zh-cn_topic_0020212656.html)](tag:hws_hk)
    **默认取值**：
    不涉及
  spec.extendParam.orderID
    string    **参数解释**：
    订单ID。
    **约束限制**：
    节点付费类型为自动付费包周期类型时，响应中会返回此字段(仅创建场景涉及)，节点池场景响应返回中无该参数。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.productID
    string    **参数解释**：
    产品ID。
    **约束限制**：
    节点付费类型为自动付费包周期类型或者节点池类型是包周期节点池时，响应中会返回此字段。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.maxPods
    integer    节点最大允许创建的实例数(Pod)，该数量包含系统默认实例，通用取值范围为16~256，节点运行时子类别为安全运行时v2(kuasar-vmm)场景取值范围为16~1024。
    
    该设置的目的为防止节点因管理过多实例而负载过重，请根据您的业务需要进行设置。
    
    节点可以创建多少个Pod，受多个参数影响，具体请参见[节点最多可以创建多少Pod](maxPods.xml)。
  spec.extendParam.periodType
    string    - month：月
    - year：年
    > 作为请求参数，billingMode为1（包周期）或2（已废弃：自动付费包周期）时生效，且为必选。
    > 作为响应参数，仅在创建包周期节点时返回。
  spec.extendParam.periodNum
    integer    订购周期数，取值范围：
    - periodType=month（周期类型为月）时，取值为[1-9]。
    - periodType=year（周期类型为年）时，取值为1。
    > 作为请求参数，billingMode为1或2（已废弃）时生效，且为必选。
    > 作为响应参数，仅在创建包周期节点时返回。
  spec.extendParam.isAutoRenew
    string    是否自动续订
    - “true”：自动续订
    - “false”：不自动续订
    > billingMode为1或2（已废弃）时生效，不填写此参数时默认不会自动续费。
  spec.extendParam.isAutoPay
    string    是否自动扣款
    
    - “true”：自动扣款
    - “false”：不自动扣款
    
    > billingMode为1或2（已废弃）时生效，billingMode为1时不填写此参数时默认不会自动扣款。（已废弃：billingMode为2时不填写此参数时默认会自动扣款）
  spec.extendParam.DockerLVMConfigOverride
    string    Docker数据盘配置项（已废弃，请使用storage字段）。默认配置示例如下：
    
    ```
    "DockerLVMConfigOverride":"dockerThinpool=vgpaas/90%VG;kubernetesLV=vgpaas/10%VG;diskType=evs;lvType=linear"
    ```
    
    默认配置在无VD类型磁盘时，会由于数据盘查找失败而出错，请根据真实盘符类型填写diskType。
    包含如下字段：
      - userLV（可选）：用户空间的大小，示例格式：vgpaas/20%VG
      - userPath（可选）：用户空间挂载路径，示例格式：/home/wqt-test
      - diskType：磁盘类型，目前只有evs、hdd和ssd三种格式
      - lvType：逻辑卷的类型，目前支持linear和striped两种，示例格式：striped
      - dockerThinpool：Docker盘的空间大小，示例格式：vgpaas/60%VG
      - kubernetesLV：Kubelet空间大小，示例格式：vgpaas/20%VG
  spec.extendParam.dockerBaseSize
    integer    **参数解释**：
    节点上单容器的可用磁盘空间大小（已废弃，请优先使用containerBaseSize参数），单位G。
    CCE节点容器运行时空间配置请参考[数据盘空间分配说明](cce_01_0341.xml)。
    **约束限制**：
    - Devicemapper模式下建议dockerBaseSize配置不超过80G，设置过大时可能会导致容器运行时初始化时间过长而启动失败，若对容器磁盘大小有特殊要求，可考虑使用挂载外部或本地存储方式代替。
    - dockerBaseSize设置仅在v1.19.16-r0、v1.21.3-r0、v1.23.3-r0及以上的集群版本中的EulerOS[/HCEOS2.0](tag:hws,hws_hk,ctc,cmcc)节点上生效。
    
    **取值范围**：
    10-500。
    **默认取值**：
    不配置该值或值为0时将使用默认值：
    - Devicemapper模式下默认值为10；
    - OverlayFS模式默认不限制单容器可用空间大小。
  spec.extendParam.containerBaseSize
    integer    **参数解释**：
    节点上单容器的可用磁盘空间大小，单位G。
    CCE节点容器运行时空间配置请参考[数据盘空间分配说明](cce_01_0341.xml)。
    **约束限制**：
    - Devicemapper模式下建议containerBaseSize配置不超过80G，设置过大时可能会导致容器运行时初始化时间过长而启动失败，若对容器磁盘大小有特殊要求，可考虑使用挂载外部或本地存储方式代替；Devicemapper模式在新版中仅有共池裸机使用，已逐步废弃。
    - containerBaseSize设置仅在新版本集群（v1.23.14-r0/v1.25.9-r0/v1.27.6-r0/v1.28.4-r0及以上）的EulerOS[/HCEOS2.0](tag:hws,hws_hk,ctc,cmcc)节点上生效。
    - 更新节点池时，不支持更新此参数。
    
    **取值范围**：
    10-500。
    **默认取值**：
    不配置该值或值为0时将使用默认值：
    - Devicemapper模式下默认值为10；
    - OverlayFS模式默认不限制单容器可用空间大小。
  spec.extendParam.offloadNode
    string    是否为CCE Turbo集群节点。
  spec.extendParam.publicKey
    string    **参数解释**：
    节点的公钥，应用于ssh密钥登录。
    **约束限制**：
    - 当选择使用密钥对方式登录节点时该配置无效
    - 创建、更新节点池场景不支持该参数
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.alpha.cce/preInstall
    string    安装前执行脚本
    > 输入的值需要经过Base64编码，方法为echo -n "待编码内容" | base64
  spec.extendParam.alpha.cce/postInstall
    string    安装后执行脚本
    > 输入的值需要经过Base64编码，方法为echo -n "待编码内容" | base64。
  spec.extendParam.alpha.cce/NodeImageID
    string    **参数解释**：
    节点自定义镜像ID，从IMS控制台获取，需要使用自定义镜像时使用此参数。
    **约束限制**：
    不涉及
    [> - 若指定了extendParam中的securityReinforcementType参数为cybersecurity，节点将开启安全等保加固功能，则节点的操作系统类型必须使用HCE2.0。](tag:hws)
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.nicMultiqueue
    string    - 弹性网卡队列数配置，默认配置示例如下：
    
    ```
    "[{\"queue\":4}]"
    ```
    
    包含如下字段：
    - queue: 弹性网卡队列数。
    - 仅在turbo集群的BMS节点时，该字段才可配置。
    - 当前支持可配置队列数以及弹性网卡数：{"1":128, "2":92, "4":92, "8":32, "16":16,"28":9}, 既1弹性网卡队列可绑定128张弹性网卡，2队列弹性网卡可绑定92张，以此类推。
    - 弹性网卡队列数越多，性能越强，但可绑定弹性网卡数越少，请根据您的需求进行配置（创建后不可修改）。
  spec.extendParam.nicThreshold
    string    - 弹性网卡预绑定比例配置，默认配置示例如下：
    ```
    "0.3:0.6"
    ```
      - 第一位小数：预绑定低水位，弹性网卡预绑定的最低比例（最小预绑定弹性网卡数 = ⌊节点的总弹性网卡数 * 预绑定低水位⌋）
      - 第二位小数：预绑定高水位，弹性网卡预绑定的最高比例（最大预绑定弹性网卡数 = ⌊节点的总弹性网卡数 * 预绑定高水位⌋）
      - BMS节点上绑定的弹性网卡数：Pod正在使用的弹性网卡数 + 最小预绑定弹性网卡数 < BMS节点上绑定的弹性网卡数 < Pod正在使用的弹性网卡数 + 最大预绑定弹性网卡数
      - BMS节点上当预绑定弹性网卡数 < 最小预绑定弹性网卡数时：会绑定弹性网卡，使得预绑定弹性网卡数 = 最小预绑定弹性网卡数
      - BMS节点上当预绑定弹性网卡数 > 最大预绑定弹性网卡数时：会定时解绑弹性网卡（约2分钟一次），直到预绑定弹性网卡数 = 最大预绑定弹性网卡数
      - 取值范围：[0.0, 1.0]; 一位小数; 低水位 <= 高水位
    - 仅在turbo集群的BMS节点时，该字段才可配置。
    - 弹性网卡预绑定能加快工作负载的创建，但会占用IP，请根据您的需求进行配置。
  spec.extendParam.chargingMode
    integer    节点的计费模式。已废弃，请使用NodeSpec中的billingMode字段。
  spec.extendParam.marketType
    string    **参数解释**：
    创建竞价实例时，需指定该参数的值为“spot”。
    **约束限制**：
    仅当billingMode=0时此参数生效
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.spotPrice
    string    **参数解释**：
    用户愿意为竞价实例每小时支付的最高价格。
    **约束限制**：
    - 仅当billingMode=0且marketType=spot时，该参数设置后生效。
    - 当billingMode=0且marketType=spot时，如果不传递spotPrice，默认使用按需购买的价格作为竞价。
    - spotPrice需要小于等于按需价格并大于等于云服务器市场价格。
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.agency_name
    string    委托的名称。
    
    委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以为CCE节点提供访问云服务器的临时凭证。
    作为响应参数仅在创建节点传入时返回该字段。
  spec.extendParam.kubeReservedMem
    integer    节点内存预留，Kubernetes相关组件预留值。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
  spec.extendParam.systemReservedMem
    integer    节点内存预留，系统组件预留值。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
  spec.extendParam.kubeReservedCpu
    integer    **参数解释**：
    节点CPU预留，Kubernetes相关组件预留值。单位为mcore。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
    **约束限制**：
    kubeReservedCpu，systemReservedCpu之和小于节点池中节点最小CPU规格的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.systemReservedCpu
    integer    **参数解释**：
    节点CPU预留，系统组件预留值。单位为mcore。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
    **约束限制**：
    kubeReservedCpu，systemReservedCpu之和小于节点池中节点最小CPU规格的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.kubeReservedPid
    integer    **参数解释**：
    节点PID预留，Kubernetes相关组件预留值。目的是为Kubernetes系统守护进程（如kubelet、container runtime等）预留指定数量的进程ID。
    **约束限制**：
    kubeReservedPid，systemReservedPid之和小于linux PID数量上限的50%。[不同OS的kernel.pid_max可能并不相同，具体请参见[修改节点进程 ID数量上限kernel.pid_max](https://support.huaweicloud.com/usermanual-cce/cce_10_0401.html#section1)](tag:hws)
    **取值范围**：
    [0,2097152] 注：CCE仅校验kernel.pid_max为4194304的场景，2022年1月30日及之前创建的节点和部分OS的kernel.pid_max会有所不同，若您更新过kernel.pid_max也需要保证kubeReservedPid，systemReservedPid之和小于linux PID数量上限。
    **默认取值**：
    不涉及
  spec.extendParam.systemReservedPid
    integer    **参数解释**：
    节点PID预留，系统组件预留值。目的是为OS系统守护进程（如 sshd、udev 等）预留指定数量的进程ID。
    **约束限制**：
    kubeReservedPid，systemReservedPid之和小于linux PID数量上限的50%。[不同OS的kernel.pid_max可能并不相同，具体请参见[修改节点进程 ID数量上限kernel.pid_max](https://support.huaweicloud.com/usermanual-cce/cce_10_0401.html#section1)](tag:hws)
    **取值范围**：
    [0,2097152] 注：CCE仅校验kernel.pid_max为4194304的场景，2022年1月30日及之前创建的节点和部分OS的kernel.pid_max会有所不同，若您更新过kernel.pid_max也需要保证kubeReservedPid，systemReservedPid之和小于linux PID数量上限。
    **默认取值**：
    不涉及
  spec.extendParam.kubeReservedStorage
    integer    **参数解释**：
    节点临时存储空间预留，Kubernetes组件预留值。目的是为Kubernetes系统守护进程（如kubelet、container runtime等）预留临时存储。单位为Gi。
    **约束限制**：
    kubeReservedStorage，systemReservedStorage之和小于容器组件所使用硬盘空间的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.systemReservedStorage
    integer    **参数解释**：
    节点临时存储空间预留，系统组件预留值。目的是为OS系统守护进程（如 sshd、udev 等）预留临时存储。单位为Gi。
    **约束限制**：
    kubeReservedStorage，systemReservedStorage之和小于容器组件所使用硬盘空间的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.init-node-password
    string    **参数解释**：
    节点密码，仅作为响应参数时，固定展示星号，节点池场景响应返回中无该参数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.securityReinforcementType
    string    **参数解释**：
    指定节点安全加固类型，当前仅支持HCE2.0镜像等保2.0三级安全加固。 等保加固会对身份鉴别、访问控制、安全审计、入侵防范、恶意代码防范进行检查并加固。[详情请参见[Huawei Cloud EulerOS 2.0等保2.0三级版镜像概述](https://support.huaweicloud.com/productdesc-hce/hce_sec_0001.html)。](tag:hws)
    若未指定此参数，则尝试用原有的值补全。如：原先HCE2.0镜像已配置安全加固，更新节点池时未指定此参数，则仍旧保持安全加固配置，若要取消，需显式指定参数值为"null"。
    **约束限制**：
    不涉及
    **取值范围**：
    - 空值：表示不开启等保加固
    - cybersecurity：表示开启等保加固
    
    **默认取值**：
    不涉及
  spec.extendParam.serverMetadataHttpTokens
    string    **参数解释**：
    是否要求携带token，默认optional。
    **约束限制**：
    不涉及
    **取值范围**：
    - optional：不要求携带token。
    - required：要求必须携带token，即IMDS服务禁用v1版本，启用v2版本。
    
    **默认取值**：
    optional
  spec.hostnameConfig.type
    string    K8S节点名称配置类型, 默认为“privateIp”。
    
    -  privateIp: 将节点私有IP作为K8S节点名称
    -  cceNodeName: 将CCE节点名称作为K8S节点名称
    
    > - 配置为cceNodeName的节点, 其节点名称、K8S节点名称以及虚机名称相同。节点名称不支持修改, 并且在ECS侧修改了虚机名称，同步云服务器时，不会将修改后的虚机名称同步到节点。
    > - 配置为cceNodeName的节点，为了避免K8S节点名称冲突，系统会自动在节点名称后添加后缀，后缀的格式为中划线(-)+五位随机字符，随机字符的取值为[a-z0-9]。
  spec.serverEnterpriseProjectID
    string    服务器企业项目ID。CCE服务不实现EPS相关特性，该字段仅用于同步服务器企业项目ID。
    创建节点/节点池场景：可指定已存在企业项目，当取值为空时，该字段继承集群企业项目属性。
    更新节点池场景：配置修改后仅会对新增节点的服务器生效，存量节点需前往EPS界面迁移。
    如果更新时不指定值，不会更新该字段。
    当该字段为空时，返回集群企业项目。
  spec.partition
    string    **参数解释**：
    表示节点所属分区。分区可以选择中心云[或者[边缘小站](https://support.huaweicloud.com/usermanual-cloudpond/ies_02_0401.html)。](tag:hws)[或者[边缘小站](https://support.huaweicloud.com/intl/zh-cn/usermanual-cloudpond/ies_02_0401.html)。](tag:hws_hk)
    **约束限制**：
    仅开启了对分布式云支持的Turbo集群支持指定该字段。
    **取值范围**：
    - center: 中心云
    - 边缘小站的可用区ID
    
    **默认取值**：
    不涉及
  spec.nodeNameTemplate.nodeNamePrefix
    string    **参数解释**：
    节点名称前缀。如果用户填写为空串或缺省，则节点名称不会增加前缀。
    **约束限制**：
    仅支持小写字母、数字、连字符（-）和点（.），必须以小写字母开头，并且符合[FRC 1123](https://tools.ietf.org/html/rfc1123)中定义的DNS子域名命名规范。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.nodeNameTemplate.nodeNameSuffix
    string    **参数解释**：
    节点名称后缀。如果用户填写为空串或缺省，则节点名称不会增加后缀。
    **约束限制**：
    仅支持小写字母、数字、连字符（-）和点（.），后缀结尾必须为小写字母或者数字，并且符合[FRC 1123](https://tools.ietf.org/html/rfc1123)中定义的DNS子域名命名规范。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.phase
    string    **参数解释**：
    节点状态：节点资源生命周期管理（如安装卸载等）状态和集群内k8s node状态的综合体现
    **约束限制**：
    不涉及
    **取值范围**：
    - Build：创建中，表示节点正处于创建过程中。
    - Installing：安装中，表示节点正处于纳管过程中。
    - Upgrading：升级中，表示节点正处于升级过程中。
    - Active：运行中，表示节点处于正常状态。
    - Abnormal：不可用，表示节点处于异常状态。
    - Deleting： 删除中，表示节点正处于删除过程中。
    - Error：错误，表示节点处于故障状态。
    - Repairing： 修复中，表示节点处于修复过程中。仅在节点所在节点池开启节点重启自愈策略时产生，基础自愈策略不产生此状态。
    - RepairFailed：修复失败，表示节点处于修复失败状态。仅在节点所在节点池开启节点重启自愈策略时产生，基础自愈策略不产生此状态。
    
    **默认取值**：
    不涉及
  status.lastProbeTime
    string    **参数解释**：
    节点最近一次状态检查时间。集群处于异常、冻结或者中间态（例如创建中）时，节点的状态检查动作可能受影响。检查时间超过5分的节点状态不具有参考意义。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.jobID
    string    **参数解释**：
    创建或删除时的任务ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.serverId
    string    **参数解释**：
    底层云服务器或裸金属节点ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.privateIP
    string    **参数解释**：
    节点主网卡私有网段IP地址。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.privateIPv6IP
    string    **参数解释**：
    节点主网卡私有网段IPv6地址。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.publicIP
    string    **参数解释**：
    节点主网卡私有网段IPv6地址。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.deleteStatus.previous_total
    integer    **参数解释**：
    集群删除时已经存在的集群资源记录总数
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.deleteStatus.current_total
    integer    **参数解释**：
    基于当前集群资源记录信息，生成实际最新资源记录总数
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.deleteStatus.updated
    integer    **参数解释**：
    集群删除时更新的资源记录总数
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.deleteStatus.added
    integer    **参数解释**：
    集群删除时更新的资源记录总数
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.deleteStatus.deleted
    integer    **参数解释**：
    集群删除时删除的资源记录总数
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.configurationUpToDate
    boolean    **参数解释**：
    节点配置是否与所属节点池的节点模板最新配置一致。
    当更新节点池os或runtime后，该节点池中存量节点的os或runtime便与节点池存在差异，configurationUpToDate参数值即为false。
    重置节点后，存量节点的os和runtime与节点池配置保持一致，configurationUpToDate参数值即为true。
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
  "kind": "Node",
  "metadata": {
    "annotations": {
      "jobid": "5ec1518c-87db-11ec-b5e5-0255ac101514",
      "resourceJobId": "5ed0d692-87db-11ec-b5e5-0255ac101514"
    },
    "name": "test-83790",
    "uid": "5ecfddfe-87db-11ec-b5e5-0255ac101514"
  },
  "spec": {
    "az": "******",
    "billingMode": 0,
    "count": 1,
    "dataVolumes": [
      {
        "size": 100,
        "volumetype": "SAS"
      }
    ],
    "extendParam": {
      "chargingMode": 0,
      "ecs:performancetype": "computingv3",
      "init-node-password": "******",
      "maxPods": 110,
      "publicKey": ""
    },
    "flavor": "c7.large.2",
    "login": {
      "sshKey": "KeyPair-001"
    },
    "nodeNicSpec": {
      "primaryNic": {
        "subnetId": "ca964acf-8468-4735-8229-97940ef6c881"
      }
    },
    "os": "EulerOS 2.5",
    "publicIP": {
      "eip": {
        "bandwidth": {}
      }
    },
    "rootVolume": {
      "size": 50,
      "volumetype": "SAS"
    },
    "runtime": {
      "name": "docker"
    },
    "storage": {
      "storageGroups": [
        {
          "cceManaged": true,
          "name": "vgpaas",
          "selectorNames": [
            "cceUse"
          ],
          "virtualSpaces": [
            {
              "name": "runtime",
              "size": "90%"
            },
            {
              "name": "kubernetes",
              "size": "10%"
            }
          ]
        }
      ],
      "storageSelectors": [
        {
          "matchLabels": {
            "count": "1",
            "size": "100",
            "volumeType": "SAS"
          },
          "name": "cceUse",
          "storageType": "evs"
        }
      ]
    }
  },
  "status": {
    "jobID": "5ec1518c-87db-11ec-b5e5-0255ac101514"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
