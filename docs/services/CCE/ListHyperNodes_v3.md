# ListHyperNodes

该API用于获取指定集群下所有超节点的详细信息。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/hypernodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --limit
    optional    integer    query    **参数解释**：
    设置每页显示的数据条数
    **约束限制**：
    不涉及
    **取值范围**：
    1到1000之间（含1和1000）的整数
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    设置从第几条数据开始显示（用于翻页），比如输入0表示从第一条数据开始，输入10表示跳过前10条，从第11条开始显示，不填时默认从第一条开始显示（即默认为0）。
    **约束限制**：
    不涉及
    **取值范围**：
    32 位非负整数
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud CCE ListHyperNodes/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].apiVersion
    string    **参数解释**：
    API版本，固定值v3。
    **约束限制**：
    该值不可修改
    **取值范围**：
    - v3
    
    **默认取值**：
    v3
  [N].kind
    string    **参数解释**：
    API类型，固定值HyperNode。
    **约束限制**：
    该值不可修改
    **取值范围**：
    - HyperNode
    
    **默认取值**：
    HyperNode
  [N].metadata.name
    string    **参数解释**：
    超节点名称。
    **约束限制**：
    不涉及
    **取值范围**：
    命名规则：以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围1-69位，且不能以中划线(-)结尾。
    **默认取值**：
    不涉及
  [N].metadata.uid
    string    **参数解释**：
    超节点ID，资源唯一标识，创建成功后自动生成，填写无效
    **约束限制**：
    不涉及
    **取值范围**：
    UUID格式
    **默认取值**：
    不涉及
  [N].metadata.creationTimestamp
    string    **参数解释**：
    创建时间，创建成功后自动生成，填写无效
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].metadata.updateTimestamp
    string    **参数解释**：
    更新时间，系统自动生成，填写无效。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].metadata.ownerReference.nodepoolName
    string    **参数解释**：
    节点池名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].metadata.ownerReference.nodepoolID
    string    **参数解释**：
    节点池ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.flavor
    string    **参数解释**：
    超节点规格
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodepoolID
    string    **参数解释**：
    所属节点池ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.az
    string    **参数解释**：
    超节点下节点所在的可用区。
    [CCE支持的可用区请参考[地区和终端节点](https://console.huaweicloud.com/apiexplorer/#/endpoint/CCE)。](tag:hws)
    [CCE支持的可用区请参考[地区和终端节点](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE)。](tag:hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.os
    string    **参数解释**：
    超节点下节点的操作系统类型。具体支持的操作系统请参见[节点操作系统说明](node-os.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.login.sshKey
    string    **参数解释**：
    选择密钥对方式登录时的密钥对名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.login.userPassword.username
    string    登录帐号，默认为“root”
  [N].spec.nodeTemplate.login.userPassword.password
    string    登录密码，若创建节点通过用户名密码方式，即使用该字段，则响应体中该字段作屏蔽展示。
    密码复杂度要求：
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?~#*）中的三种。
    - 密码不能包含用户名或用户名的逆序。
    创建节点时password字段需要加盐加密，具体方法请参见[创建节点时password字段加盐加密](add-salt.xml)。
  [N].spec.nodeTemplate.login.removeUserPassword
    boolean    **参数解释**：
    更新节点池时，移除当前节点池密码方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置userPassword
    **取值范围**：
    不涉及
    **默认取值**：
    false
  [N].spec.nodeTemplate.login.removeSSHKey
    boolean    **参数解释**：
    更新节点池时，移除当前节点池密钥对方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置sshKey
    **取值范围**：
    不涉及
    **默认取值**：
    false
  [N].spec.nodeTemplate.rootVolume.size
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
  [N].spec.nodeTemplate.rootVolume.volumetype
    string    磁盘类型，取值请参见创建云服务器 中“root_volume字段数据结构说明”。
    
    - SAS：高IO，是指由SAS存储提供资源的磁盘类型。
    - SSD：超高IO，是指由SSD存储提供资源的磁盘类型。
    - SATA：普通IO，是指由SATA存储提供资源的磁盘类型。EVS已下线SATA磁盘，仅存量节点有此类型的磁盘。
    [- ESSD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- GPSDD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- ESSD2：极速型SSD V2云硬盘，是指由极速型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [- GPSSD2：通用型SSD V2云硬盘，是指由通用型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [> 了解不同磁盘类型的详细信息，链接请参见[创建云服务器](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。](tag:hws)
  [N].spec.nodeTemplate.rootVolume.iops
    integer    给云硬盘配置iops，购买GPSSD2、ESSD2类型的云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2、ESSD2类型的iops大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  [N].spec.nodeTemplate.rootVolume.throughput
    integer    给云硬盘配置吞吐量，单位是MiB/s，购买GPSSD2类型云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2类型的吞吐量大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  [N].spec.nodeTemplate.rootVolume.extendParam.{*}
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
  [N].spec.nodeTemplate.rootVolume.cluster_id
    string    云服务器系统盘对应的存储池的ID。仅用作专属云集群，专属分布式存储DSS的存储池ID，即dssPoolID。
    
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws)
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/intl/zh-cn/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws_hk)
  [N].spec.nodeTemplate.rootVolume.cluster_type
    string    云服务器系统盘对应的磁盘存储类型。仅用作专属云集群，固定取值为dss。
  [N].spec.nodeTemplate.rootVolume.hw:passthrough
    boolean    - 使用SDI规格创建虚拟机时请关注该参数，如果该参数值为true，说明创建的为SCSI类型的卷
    - 节点池类型为ElasticBMS时，此参数必须填写为true
    - 如存在节点规格涉及本地盘并同时使用云硬盘场景时，请设置磁盘初始化配置管理参数，参见[节点磁盘挂载](node_storage_example.xml)。
  [N].spec.nodeTemplate.rootVolume.metadata.__system__encrypted
    string    表示云硬盘加密功能的字段，'0'代表不加密，'1'代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  [N].spec.nodeTemplate.rootVolume.metadata.__system__cmkid
    string    用户主密钥ID，是metadata中的表示加密功能的字段，与__system__encrypted配合使用。
  [N].spec.nodeTemplate.dataVolumes.[N].size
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
  [N].spec.nodeTemplate.dataVolumes.[N].volumetype
    string    磁盘类型，取值请参见创建云服务器 中“root_volume字段数据结构说明”。
    
    - SAS：高IO，是指由SAS存储提供资源的磁盘类型。
    - SSD：超高IO，是指由SSD存储提供资源的磁盘类型。
    - SATA：普通IO，是指由SATA存储提供资源的磁盘类型。EVS已下线SATA磁盘，仅存量节点有此类型的磁盘。
    [- ESSD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- GPSDD：通用型SSD云硬盘，是指由SSD存储提供资源的磁盘类型。](tag:hws)
    [- ESSD2：极速型SSD V2云硬盘，是指由极速型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [- GPSSD2：通用型SSD V2云硬盘，是指由通用型SSD V2存储提供资源的磁盘类型。](tag:hws)
    [> 了解不同磁盘类型的详细信息，链接请参见[创建云服务器](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。](tag:hws)
  [N].spec.nodeTemplate.dataVolumes.[N].iops
    integer    给云硬盘配置iops，购买GPSSD2、ESSD2类型的云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2、ESSD2类型的iops大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  [N].spec.nodeTemplate.dataVolumes.[N].throughput
    integer    给云硬盘配置吞吐量，单位是MiB/s，购买GPSSD2类型云硬盘时必填，其他类型不能设置。
    > - 只支持按需计费。
    > - 了解GPSSD2类型的吞吐量大小范围，请参见[云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  [N].spec.nodeTemplate.dataVolumes.[N].extendParam.{*}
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
  [N].spec.nodeTemplate.dataVolumes.[N].cluster_id
    string    云服务器系统盘对应的存储池的ID。仅用作专属云集群，专属分布式存储DSS的存储池ID，即dssPoolID。
    
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws)
    [获取方法请参见[获取单个专属分布式存储池详情](https://support.huaweicloud.com/intl/zh-cn/api-dss/dss_02_1001.html)中“表3 响应参数”的ID字段。](tag:hws_hk)
  [N].spec.nodeTemplate.dataVolumes.[N].cluster_type
    string    云服务器系统盘对应的磁盘存储类型。仅用作专属云集群，固定取值为dss。
  [N].spec.nodeTemplate.dataVolumes.[N].hw:passthrough
    boolean    - 使用SDI规格创建虚拟机时请关注该参数，如果该参数值为true，说明创建的为SCSI类型的卷
    - 节点池类型为ElasticBMS时，此参数必须填写为true
    - 如存在节点规格涉及本地盘并同时使用云硬盘场景时，请设置磁盘初始化配置管理参数，参见[节点磁盘挂载](node_storage_example.xml)。
  [N].spec.nodeTemplate.dataVolumes.[N].metadata.__system__encrypted
    string    表示云硬盘加密功能的字段，'0'代表不加密，'1'代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  [N].spec.nodeTemplate.dataVolumes.[N].metadata.__system__cmkid
    string    用户主密钥ID，是metadata中的表示加密功能的字段，与__system__encrypted配合使用。
  [N].spec.nodeTemplate.storage.storageSelectors.[N].name
    string    selector的名字，作为storageGroup中selectorNames的索引，因此各个selector间的名字不能重复。
  [N].spec.nodeTemplate.storage.storageSelectors.[N].storageType
    string    存储类型，当前仅支持evs（云硬盘）或local（本地盘）；local存储类型不支持磁盘选择，所有本地盘将被组成一个VG，因此也仅允许只有一个local类型的storageSelector。
  [N].spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.size
    string    匹配的磁盘大小，不填则无磁盘大小限制。例如：100.
  [N].spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.volumeType
    string    **参数解释**：
    云硬盘类型，目前支持SSD、GPSSD、SAS、ESSD、SATA等，不填则无云硬盘类型限制。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.iops
    string    匹配的磁盘iops大小，不填则无磁盘iops大小限制。当需要选择GPSSD2或ESSD2类型磁盘时，配置iops来准确选择磁盘。例如：3000.
  [N].spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.throughput
    string    匹配的磁盘吞吐量大小，不填则无磁盘吞吐量大小限制。当需要选择GPSSD2类型磁盘时，配置throughput来准确选择磁盘。例如：125.
  [N].spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.metadataEncrypted
    string    磁盘加密标识符，0代表不加密，1代表加密。
  [N].spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.metadataCmkid
    string    加密磁盘的用户主密钥ID，长度为36字节的字符串。
  [N].spec.nodeTemplate.storage.storageSelectors.[N].matchLabels.count
    string    磁盘选择个数，不填则选择所有此类磁盘。
  [N].spec.nodeTemplate.storage.storageGroups.[N].name
    string    storageGroups的名字，作为虚拟存储组的名字，因此各个group名字不能重复。
    > - 当cceManaged=ture时，name必须为：vgpass。
    > - 当数据盘作为临时存储卷时：name必须为：vg-everest-localvolume-ephemeral。
    > - 当数据盘作为持久存储卷时：name必须为：vg-everest-localvolume-persistent。
  [N].spec.nodeTemplate.storage.storageGroups.[N].cceManaged
    boolean    k8s及runtime所属存储空间。有且仅有一个group被设置为true，不填默认false。
  [N].spec.nodeTemplate.storage.storageGroups.[N].selectorNames.[N]
    array<string>    **参数解释**：
    对应storageSelectors中的name，一个group可选择多个selector；但一个selector只能被一个group选择。
    **约束限制**：
    系统组件无法分别存储于系统盘与数据盘中，因此选择selector的type为system时，group只能选择一个selector。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].name
    string    virtualSpace的名称，当前仅支持四种类型：share、kubernetes、runtime、user。
    - share：共享磁盘空间配置(取消runtime和kubernetes分区)，需配置lvmConfig；
    - kubernetes：k8s空间配置，需配置lvmConfig；
    - runtime：运行时空间配置，需配置runtimeConfig；
    - user：用户空间配置，需配置lvmConfig
  [N].spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].size
    string    **参数解释**：
    virtualSpace的大小，仅支持整数百分比。例如：90%。
    **约束限制**：
    - 同一StorageGroup内所有VirtualSpace的size之和≤100%
    - 单个VirtualSpace的size必须≥1%且≤100%
    **取值范围**：
    1% ~ 100%
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.lvType
    string    LVM写入模式：linear、striped。linear：线性模式；striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  [N].spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.path
    string    磁盘挂载路径。仅在用户配置中生效。支持包含：数字、大小写字母、点、中划线、下划线的绝对路径。
  [N].spec.nodeTemplate.storage.storageGroups.[N].virtualSpaces.[N].runtimeConfig.lvType
    string    LVM写入模式：linear、striped。linear：线性模式；striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  [N].spec.nodeTemplate.k8sTags.{*}
    string    **参数解释**：
    超节点创建时下发到节点上的 k8s 标签，格式为key/value键值对。
    示例：
    ```
    "k8sTags": {
      "key": "value"
    }
    ```
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.runtime.name
    string    容器运行时，默认场景：
    - v1.25以下集群：默认为"docker"
    - v1.25及以上集群，随操作系统变化，默认的容器运行时不同：操作系统为EulerOS 2.5[、EulerOS 2.8](tag:hws,hws_hk)的节点默认为"docker"，其余操作系统的节点默认为"containerd"
  [N].spec.nodeTemplate.runtime.runtimeClass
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
  [N].spec.nodeTemplate.extendParam.ecs:performancetype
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
  [N].spec.nodeTemplate.extendParam.orderID
    string    **参数解释**：
    订单ID。
    **约束限制**：
    节点付费类型为自动付费包周期类型时，响应中会返回此字段(仅创建场景涉及)，节点池场景响应返回中无该参数。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.productID
    string    **参数解释**：
    产品ID。
    **约束限制**：
    节点付费类型为自动付费包周期类型或者节点池类型是包周期节点池时，响应中会返回此字段。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.maxPods
    integer    节点最大允许创建的实例数(Pod)，该数量包含系统默认实例，通用取值范围为16~256，节点运行时子类别为安全运行时v2(kuasar-vmm)场景取值范围为16~1024。
    
    该设置的目的为防止节点因管理过多实例而负载过重，请根据您的业务需要进行设置。
    
    节点可以创建多少个Pod，受多个参数影响，具体请参见[节点最多可以创建多少Pod](maxPods.xml)。
  [N].spec.nodeTemplate.extendParam.periodType
    string    - month：月
    - year：年
    > 作为请求参数，billingMode为1（包周期）或2（已废弃：自动付费包周期）时生效，且为必选。
    > 作为响应参数，仅在创建包周期节点时返回。
  [N].spec.nodeTemplate.extendParam.periodNum
    integer    订购周期数，取值范围：
    - periodType=month（周期类型为月）时，取值为[1-9]。
    - periodType=year（周期类型为年）时，取值为1。
    > 作为请求参数，billingMode为1或2（已废弃）时生效，且为必选。
    > 作为响应参数，仅在创建包周期节点时返回。
  [N].spec.nodeTemplate.extendParam.isAutoRenew
    string    是否自动续订
    - “true”：自动续订
    - “false”：不自动续订
    > billingMode为1或2（已废弃）时生效，不填写此参数时默认不会自动续费。
  [N].spec.nodeTemplate.extendParam.isAutoPay
    string    是否自动扣款
    
    - “true”：自动扣款
    - “false”：不自动扣款
    
    > billingMode为1或2（已废弃）时生效，billingMode为1时不填写此参数时默认不会自动扣款。（已废弃：billingMode为2时不填写此参数时默认会自动扣款）
  [N].spec.nodeTemplate.extendParam.DockerLVMConfigOverride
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
  [N].spec.nodeTemplate.extendParam.dockerBaseSize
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
  [N].spec.nodeTemplate.extendParam.containerBaseSize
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
  [N].spec.nodeTemplate.extendParam.offloadNode
    string    是否为CCE Turbo集群节点。
  [N].spec.nodeTemplate.extendParam.publicKey
    string    **参数解释**：
    节点的公钥，应用于ssh密钥登录。
    **约束限制**：
    - 当选择使用密钥对方式登录节点时该配置无效
    - 创建、更新节点池场景不支持该参数
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.alpha.cce/preInstall
    string    安装前执行脚本
    > 输入的值需要经过Base64编码，方法为echo -n "待编码内容" | base64
  [N].spec.nodeTemplate.extendParam.alpha.cce/postInstall
    string    安装后执行脚本
    > 输入的值需要经过Base64编码，方法为echo -n "待编码内容" | base64。
  [N].spec.nodeTemplate.extendParam.alpha.cce/NodeImageID
    string    **参数解释**：
    节点自定义镜像ID，从IMS控制台获取，需要使用自定义镜像时使用此参数。
    **约束限制**：
    不涉及
    [> - 若指定了extendParam中的securityReinforcementType参数为cybersecurity，节点将开启安全等保加固功能，则节点的操作系统类型必须使用HCE2.0。](tag:hws)
    
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.nicMultiqueue
    string    - 弹性网卡队列数配置，默认配置示例如下：
    
    ```
    "[{\"queue\":4}]"
    ```
    
    包含如下字段：
    - queue: 弹性网卡队列数。
    - 仅在turbo集群的BMS节点时，该字段才可配置。
    - 当前支持可配置队列数以及弹性网卡数：{"1":128, "2":92, "4":92, "8":32, "16":16,"28":9}, 既1弹性网卡队列可绑定128张弹性网卡，2队列弹性网卡可绑定92张，以此类推。
    - 弹性网卡队列数越多，性能越强，但可绑定弹性网卡数越少，请根据您的需求进行配置（创建后不可修改）。
  [N].spec.nodeTemplate.extendParam.nicThreshold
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
  [N].spec.nodeTemplate.extendParam.chargingMode
    integer    节点的计费模式。已废弃，请使用NodeSpec中的billingMode字段。
  [N].spec.nodeTemplate.extendParam.marketType
    string    **参数解释**：
    创建竞价实例时，需指定该参数的值为“spot”。
    **约束限制**：
    仅当billingMode=0时此参数生效
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.spotPrice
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
  [N].spec.nodeTemplate.extendParam.agency_name
    string    委托的名称。
    
    委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以为CCE节点提供访问云服务器的临时凭证。
    作为响应参数仅在创建节点传入时返回该字段。
  [N].spec.nodeTemplate.extendParam.kubeReservedMem
    integer    节点内存预留，Kubernetes相关组件预留值。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
  [N].spec.nodeTemplate.extendParam.systemReservedMem
    integer    节点内存预留，系统组件预留值。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
  [N].spec.nodeTemplate.extendParam.kubeReservedCpu
    integer    **参数解释**：
    节点CPU预留，Kubernetes相关组件预留值。单位为mcore。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
    **约束限制**：
    kubeReservedCpu，systemReservedCpu之和小于节点池中节点最小CPU规格的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.systemReservedCpu
    integer    **参数解释**：
    节点CPU预留，系统组件预留值。单位为mcore。[随节点规格变动，具体请参见[节点预留资源策略说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0178.html)。](tag:hws)
    **约束限制**：
    kubeReservedCpu，systemReservedCpu之和小于节点池中节点最小CPU规格的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.kubeReservedPid
    integer    **参数解释**：
    节点PID预留，Kubernetes相关组件预留值。目的是为Kubernetes系统守护进程（如kubelet、container runtime等）预留指定数量的进程ID。
    **约束限制**：
    kubeReservedPid，systemReservedPid之和小于linux PID数量上限的50%。[不同OS的kernel.pid_max可能并不相同，具体请参见[修改节点进程 ID数量上限kernel.pid_max](https://support.huaweicloud.com/usermanual-cce/cce_10_0401.html#section1)](tag:hws)
    **取值范围**：
    [0,2097152] 注：CCE仅校验kernel.pid_max为4194304的场景，2022年1月30日及之前创建的节点和部分OS的kernel.pid_max会有所不同，若您更新过kernel.pid_max也需要保证kubeReservedPid，systemReservedPid之和小于linux PID数量上限。
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.systemReservedPid
    integer    **参数解释**：
    节点PID预留，系统组件预留值。目的是为OS系统守护进程（如 sshd、udev 等）预留指定数量的进程ID。
    **约束限制**：
    kubeReservedPid，systemReservedPid之和小于linux PID数量上限的50%。[不同OS的kernel.pid_max可能并不相同，具体请参见[修改节点进程 ID数量上限kernel.pid_max](https://support.huaweicloud.com/usermanual-cce/cce_10_0401.html#section1)](tag:hws)
    **取值范围**：
    [0,2097152] 注：CCE仅校验kernel.pid_max为4194304的场景，2022年1月30日及之前创建的节点和部分OS的kernel.pid_max会有所不同，若您更新过kernel.pid_max也需要保证kubeReservedPid，systemReservedPid之和小于linux PID数量上限。
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.kubeReservedStorage
    integer    **参数解释**：
    节点临时存储空间预留，Kubernetes组件预留值。目的是为Kubernetes系统守护进程（如kubelet、container runtime等）预留临时存储。单位为Gi。
    **约束限制**：
    kubeReservedStorage，systemReservedStorage之和小于容器组件所使用硬盘空间的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.systemReservedStorage
    integer    **参数解释**：
    节点临时存储空间预留，系统组件预留值。目的是为OS系统守护进程（如 sshd、udev 等）预留临时存储。单位为Gi。
    **约束限制**：
    kubeReservedStorage，systemReservedStorage之和小于容器组件所使用硬盘空间的50%。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.init-node-password
    string    **参数解释**：
    节点密码，仅作为响应参数时，固定展示星号，节点池场景响应返回中无该参数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].spec.nodeTemplate.extendParam.securityReinforcementType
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
  [N].spec.nodeTemplate.extendParam.serverMetadataHttpTokens
    string    **参数解释**：
    是否要求携带token，默认optional。
    **约束限制**：
    不涉及
    **取值范围**：
    - optional：不要求携带token。
    - required：要求必须携带token，即IMDS服务禁用v1版本，启用v2版本。
    
    **默认取值**：
    optional
  [N].spec.nodeTemplate.hostnameConfig.type
    string    K8S节点名称配置类型, 默认为“privateIp”。
    
    -  privateIp: 将节点私有IP作为K8S节点名称
    -  cceNodeName: 将CCE节点名称作为K8S节点名称
    
    > - 配置为cceNodeName的节点, 其节点名称、K8S节点名称以及虚机名称相同。节点名称不支持修改, 并且在ECS侧修改了虚机名称，同步云服务器时，不会将修改后的虚机名称同步到节点。
    > - 配置为cceNodeName的节点，为了避免K8S节点名称冲突，系统会自动在节点名称后添加后缀，后缀的格式为中划线(-)+五位随机字符，随机字符的取值为[a-z0-9]。
  [N].spec.chargeMode
    string    **参数解释**：
    付费方式
    **约束限制**：
    不涉及
    **取值范围**：
    - prepaid：预付费，即包年包月；
    - postpaid：后付费，即按需付费；
    
    **默认取值**：
    不涉及
  [N].status.phase
    string    **参数解释**：
    超节点状态
    **约束限制**：
    不涉及
    **取值范围**：
    - provisioning：创建中。
    - active：整体可用，代表超节点下所有节点都可用。
    - partially-available：超节点下存在不可用节点时会从 active 转成此状态。
    - error：错误状态。
    - deleting：删除中。
    - reinstalling：重置中。
    - scaling：扩容或缩容中。
    
    **默认取值**：
    不涉及
  [N].status.instanceID
    string    **参数解释**：
    超节点ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  [N].status.currentNode
    integer    **参数解释**：
    超节点下节点总数
    **约束限制**：
    不涉及
    **取值范围**：
    大于等于0的整数
    **默认取值**：
    不涉及
  [N].status.deletingNode
    integer    **参数解释**：
    超节点下处于删除中的节点数
    **约束限制**：
    不涉及
    **取值范围**：
    大于等于0的整数
    **默认取值**：
    不涉及
  [N].status.creatingNode
    integer    **参数解释**：
    超节点下处于创建中的节点数
    **约束限制**：
    不涉及
    **取值范围**：
    大于等于0的整数
    **默认取值**：
    不涉及
  [N].status.activeNode
    integer    **参数解释**：
    超节点下处于可用状态的节点数
    **约束限制**：
    不涉及
    **取值范围**：
    大于等于0的整数
    **默认取值**：
    不涉及
  [N].status.isStatic
    boolean    **参数解释**：
    超节点是否为纳管节点。纳管节点指用户已有的存量服务器接入CCE集群，而非由CCE自动创建的ECS/BMS。
    **约束限制**：
    不涉及
    **取值范围**：
    - true：纳管节点，服务器在加入集群前已存在，删除超节点时不会释放底层云服务器资源。
    - false：CCE创建的节点，生命周期由CCE管理，删除时会释放底层资源。
    **默认取值**：
    false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "apiVersion": "v3",
    "kind": "HyperNode",
    "metadata": {
      "creationTimestamp": "2025-07-09 09:20:47.33121 +0000 UTC",
      "name": "example-hypernode",
      "uid": "ff6f0e64-5ca5-11f0-99c9-0255ac10007d",
      "updateTimestamp": "2025-07-09 09:41:21.179737 +0000 UTC"
    },
    "spec": {
      "chargeMode": "prepaid",
      "flavor": "kat3ne-8-800t.48xlarge.8.matrix_0507_cy",
      "nodeTemplate": {
        "az": "cn-southwest-249a",
        "dataVolumes": [
          {
            "hw:passthrough": true,
            "size": 100,
            "volumetype": "SSD"
          }
        ],
        "extendParam": {
          "alpha.cce/NodeImageID": "17ce78b8-3b55-42f7-a818-3210539b36b1",
          "alpha.cce/postInstall": "ZWNobyBoZWxsbyA+IC9wb3N0LnR4dA==",
          "alpha.cce/preInstall": "ZWNobyBoZWxsbyA+IC9wcmUudHh0",
          "containerBaseSize": 10,
          "maxPods": 32,
          "publicKey": ""
        },
        "hostnameConfig": {},
        "k8sTags": {
          "accelerator/huawei-npu": "",
          "cce.cloud.com/cce-nodepool": "hypernode-nodepool-wx-test-update-2",
          "test": "abcd",
          "volcano.sh/hypercluster": "50e537b1-57f8-4930-a308-b14cbadf1fa4",
          "volcano.sh/hypernode": "ff6f0e64-5ca5-11f0-99c9-0255ac10007d"
        },
        "login": {
          "userPassword": {
            "password": "******",
            "username": "root"
          }
        },
        "os": "Huawei Cloud EulerOS 2.0",
        "rootVolume": {
          "size": 50,
          "volumetype": "SSD"
        },
        "runtime": {
          "name": "containerd"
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
                  "lvmConfig": {
                    "lvType": "linear"
                  },
                  "name": "share",
                  "size": "100%"
                }
              ]
            }
          ],
          "storageSelectors": [
            {
              "matchLabels": {
                "count": "1",
                "size": "100",
                "volumeType": "SSD"
              },
              "name": "cceUse",
              "storageType": "evs"
            }
          ]
        }
      },
      "nodepoolID": "a7ff7919-564a-11f0-97e8-0255ac10007d"
    },
    "status": {
      "activeNode": 0,
      "creatingNode": 0,
      "currentNode": 1,
      "deletingNode": 0,
      "instanceID": "2dc90f06-198a-40de-96de-644025985cfb",
      "isStatic": true,
      "phase": "partially-available"
    }
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
