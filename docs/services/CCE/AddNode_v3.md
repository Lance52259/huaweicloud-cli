# AddNode

该API用于在指定集群下纳管节点。
>集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/add`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --apiVersion
    required    string    body    **参数解释**：
    API版本
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  --kind
    required    string    body    **参数解释**：
    API类型
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    List
  --nodeList.[N].serverID
    required    string    body    **参数解释**：
    服务器ID，从ECS/BMS控制台获取。
    > 获取方式:在控制台的“服务列表”中，单击“计算 > 弹性云服务器 ECS/裸金属服务器 BMS”，单击服务器的名称，在服务器详情页的“基本信息”页签下找到“ID”字段复制即可。
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.os
    required    string    body    **参数解释**：
    操作系统。指定自定义镜像场景将以IMS镜像的实际操作系统版本为准。请选择当前集群支持的操作系统版本。[例如Huawei Cloud EulerOS 2.0、Ubuntu 22.04、EulerOS 2.9、CentOS 7.6、EulerOS 2.8。](tag:hws,hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.extendParam.alpha.cce/NodeImageID
    optional    string    body    **参数解释**:
    指定待切换目标操作系统所使用的用户镜像ID，已废弃。
    指定此参数等价于指定ReinstallVolumeSpec中imageID，原取值将被覆盖。
    **约束限制**:
    不涉及
    **取值范围**:
    不涉及
    **默认取值**:
    不涉及
  --nodeList.[N].spec.hostnameConfig.type
    optional    string    body    K8S节点名称配置类型, 默认为“privateIp”。
    
    -  privateIp: 将节点私有IP作为K8S节点名称
    -  cceNodeName: 将CCE节点名称作为K8S节点名称
    
    > - 配置为cceNodeName的节点, 其节点名称、K8S节点名称以及虚机名称相同。节点名称不支持修改, 并且在ECS侧修改了虚机名称，同步云服务器时，不会将修改后的虚机名称同步到节点。
    > - 配置为cceNodeName的节点，为了避免K8S节点名称冲突，系统会自动在节点名称后添加后缀，后缀的格式为中划线(-)+五位随机字符，随机字符的取值为[a-z0-9]。
  --nodeList.[N].spec.initializedConditions.[N]
    optional    array<string>    body    **参数解释**：
    自定义初始化标记，默认值为空。
    
    CCE节点在初始化完成之前，会打上初始化未完成污点（node.cloudprovider.kubernetes.io/uninitialized）防止pod调度到节点上。用户在纳管/重置节点时，可以通过设置initializedConditions参数，控制污点的移除时间（默认不设置超时时间）。
    
    使用示例如下：
    1. 纳管/重置节点，传入参数 "initializedConditions": ["CCEInitial", "CustomedInitial"]；
    2. 用户在执行完自定义初始化操作后，调用k8s接口（例如PATCH /v1/nodes/{node_ip}/status）更新节点的conditions，插入type为CCEInitial、CustomedInitial的两个标记，状态为True；
    3. CCE组件轮询节点的status.Conditions，查看是否存在type为CCEInitial、CustomedInitial的condition，若存在且status字段值为True，认为节点初始化完成，则移除初始化污点；
    4. initializedConditions支持设置超时时间，用户可以在创节点时传入，如："initializedConditions": ["CCEInitial:15m", "CustomedInitial:15m"]，表示超时时间为15分钟，达到超时时间后，当CCE组件轮询到节点时会自动忽略初始化condition，移除初始化污点。
    
    节点Conditions示例如下：
    ```
    status:
      conditions:
      - type: CCEInitial
        status: 'True'
      - type: CustomedInitial
        status: 'True'
    ```
    
    **约束限制**：
    - initializedConditions中超时时间取值范围为[1-99]秒
    - 必须以字母、数字组成，长度范围1-20位。
    - 标记数量不超过2个。
    - 超时时间仅支持分钟(m)单位。
  --nodeList.[N].spec.k8sOptions.labels.{*}
    optional    string    body    **参数解释**：
    格式为key/value键值对。
    **约束限制**：
    键值对个数不超过20条。
    - Key：必须以字母或数字开头，可以包含字母、数字、连字符、下划线和点，最长63个字符；另外可以使用DNS子域作为前缀，例如example.com/my-key，DNS子域最长253个字符。
    - Value：可以为空或者非空字符串，非空字符串必须以字符或数字开头和结尾，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    
    示例：
    ```
    "k8sTags": {
      "key": "value"
    }
    ```
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.k8sOptions.maxPods
    optional    integer    body    **参数解释**：
    节点最大允许创建的实例数(Pod)，该数量包含系统默认实例。
    该设置的目的为防止节点因管理过多实例而负载过重，请根据您的业务需要进行设置。
    节点可以创建多少个Pod，受多个参数影响，具体请参见[节点可创建的最大Pod数量说明](maxPods.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    通用取值范围为16~256，节点运行时子类别为安全运行时v2(kuasar-vmm)场景取值范围为16~1024。
    **默认取值**：
    不涉及
  --nodeList.[N].spec.k8sOptions.nicMultiqueue
    optional    string    body    - 弹性网卡队列数配置，默认配置示例如下：
    ```
    "[{\"queue\":4}]"
    ```
    包含如下字段：
    - queue: 弹性网卡队列数。
    - 仅在turbo集群的BMS节点时，该字段才可配置。
    - 当前支持可配置队列数以及弹性网卡数：{"1":128, "2":92, "4":92, "8":32, "16":16,"28":9}, 既1弹性网卡队列可绑定128张弹性网卡，2队列弹性网卡可绑定92张，以此类推。
    - 弹性网卡队列数越多，性能越强，但可绑定弹性网卡数越少，请根据您的需求进行配置（创建后不可修改）。
  --nodeList.[N].spec.k8sOptions.nicThreshold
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
  --nodeList.[N].spec.k8sOptions.taints.[N].effect
    optional    string    body    **参数解释**：
    K8s污点的作用效果。
    **约束限制**：
    不涉及
    **取值范围**：
    只可选NoSchedule，PreferNoSchedule或NoExecute。
    **默认取值**：
    不涉及
  --nodeList.[N].spec.k8sOptions.taints.[N].key
    optional    string    body    **参数解释**：
    K8s污点的键。
    **约束限制**：
    必须以字母或数字开头和结尾，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.k8sOptions.taints.[N].value
    optional    string    body    **参数解释**：
    K8s污点的值。
    **约束限制**：
    必须以字母或数字开头和结尾，可以包含字母、数字、连字符、下划线和点，最长63个字符。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.lifecycle.postInstall
    optional    string    body    **参数解释**：
    安装后执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.lifecycle.preInstall
    optional    string    body    **参数解释**：
    安装前执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.lifecycle.waitPostInstallFinish
    optional    boolean    body    **参数解释：**
    该参数用于控制重置/纳管/批量重置节点时， **post-install脚本执行完成前允许节点调度** 的行为。当操作的节点属于节点池时，以节点池相关配置为准。当该参数未设置或者为false时，在kubernetes节点就绪时，容器即可被调度到可用节点。当该参数为true时，在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    - false：在kubernetes节点就绪时，容器即可被调度到可用节点。          
    - true：在kubernetes节点就绪时且post-install脚本执行完成时，容器才可被调度到可用节点。
    
    **默认取值：**
    false
  --nodeList.[N].spec.login.removeSSHKey
    optional    boolean    body    **参数解释**：
    更新节点池时，移除当前节点池密钥对方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置sshKey
    **取值范围**：
    不涉及
    **默认取值**：
    false
  --nodeList.[N].spec.login.removeUserPassword
    optional    boolean    body    **参数解释**：
    更新节点池时，移除当前节点池密码方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置userPassword
    **取值范围**：
    不涉及
    **默认取值**：
    false
  --nodeList.[N].spec.login.sshKey
    optional    string    body    **参数解释**：
    选择密钥对方式登录时的密钥对名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.login.userPassword.password
    optional    string    body    登录密码，若创建节点通过用户名密码方式，即使用该字段，则响应体中该字段作屏蔽展示。
    密码复杂度要求：
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?~#*）中的三种。
    - 密码不能包含用户名或用户名的逆序。
    创建节点时password字段需要加盐加密，具体方法请参见[创建节点时password字段加盐加密](add-salt.xml)。
  --nodeList.[N].spec.login.userPassword.username
    optional    string    body    登录帐号，默认为“root”
  --nodeList.[N].spec.name
    optional    string    body    **参数解释**：
    节点名称
    > 重装时指定将修改节点名称，且服务器名称会同步修改。默认以服务器当前名称作为节点名称。
    
    **约束限制**：
    命名规则：以小写字母开头，由小写字母、数字、中划线(-)、点(.)组成，长度范围1-56位。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.runtimeConfig.containerBaseSize
    optional    integer    body    **参数解释**：
    节点上单容器的可用磁盘空间大小，单位G。
    > - 更新节点池时，不支持更新此参数
    > - 不配置该值或值为0时将使用默认值，OverlayFS模式默认不限制单容器可用空间大小；Devicemapper模式下默认值为10，且containerBaseSize设置仅在新版本集群（v1.23.14-r0/v1.25.9-r0/v1.27.6-r0/v1.28.4-r0及以上）的EulerOS[/HCEOS2.0](tag:hws,hws_hk,ctc,cmcc)节点上生效。          
    > - CCE节点容器运行时空间配置请参考[数据盘空间分配说明](cce_01_0341.xml)。       
    > - Devicemapper模式下建议containerBaseSize配置不超过80G，设置过大时可能会导致容器运行时初始化时间过长而启动失败，若对容器磁盘大小有特殊要求，可考虑使用挂载外部或本地存储方式代替；Devicemapper模式在新版中仅有共池裸机使用，已逐步废弃。
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.runtimeConfig.dockerBaseSize
    optional    integer    body    **参数解释**:
    节点上单容器的可用磁盘空间大小（已废弃，请优先使用containerBaseSize参数），单位G。
    
    不配置该值或值为0时将使用默认值，Devicemapper模式下默认值为10；OverlayFS模式默认不限制单容器可用空间大小，且dockerBaseSize设置仅在新版本集群的EulerOS[/HCEOS2.0](tag:hws,hws_hk,ctc,cmcc)节点上生效。
    
    CCE节点容器运行时空间配置请参考[数据盘空间分配说明](cce_01_0341.xml)。
    
    Devicemapper模式下建议dockerBaseSize配置不超过80G，设置过大时可能会导致容器运行时初始化时间过长而启动失败，若对容器磁盘大小有特殊要求，可考虑使用挂载外部或本地存储方式代替。
    **约束限制**:
    不涉及
    **取值范围**:
    不涉及
    **默认取值**:
    不涉及
  --nodeList.[N].spec.runtimeConfig.runtime.name
    optional    string    body    容器运行时，默认场景：
    - v1.25以下集群：默认为"docker"
    - v1.25及以上集群，随操作系统变化，默认的容器运行时不同：操作系统为EulerOS 2.5[、EulerOS 2.8](tag:hws,hws_hk)的节点默认为"docker"，其余操作系统的节点默认为"containerd"
  --nodeList.[N].spec.runtimeConfig.runtime.runtimeClass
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
  --nodeList.[N].spec.securityReinforcementType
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
  --nodeList.[N].spec.serverConfig.rootVolume.cmkID
    optional    string    body    **参数解释**：
    用户主密钥ID。默认为空时，表示云硬盘不加密。
    [> 获取密钥ID的方法请参考：[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)](tag:hws)
    [> 获取密钥ID的方法请参考：[查询密钥列表](https://support.huaweicloud.com/intl/zh-cn/api-dew/ListKeys.html)](tag:hws_hk)
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.serverConfig.rootVolume.imageID
    optional    string    body    **参数解释**：
    用户自定义镜像ID
    > 获取方式:在控制台的“服务列表”中，单击“计算 > 镜像服务 > 私有镜像”，单击镜像的名称，在服务器详情页的“基本信息”页签下找到“镜像ID”字段复制即可。
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.serverConfig.userTags.[N].key
    optional    string    body    云服务器标签的键。不得以"CCE-"或"__type_baremetal"开头
  --nodeList.[N].spec.serverConfig.userTags.[N].value
    optional    string    body    云服务器标签的值
  --nodeList.[N].spec.volumeConfig.lvmConfig
    optional    string    body    **参数解释**:
    Docker数据盘配置项(已废弃)。
    
    默认配置示例如下：
    ```
    "lvmConfig":"dockerThinpool=vgpaas/90%VG;kubernetesLV=vgpaas/10%VG;diskType=evs;lvType=linear"
    ```
    
    包含如下字段：
      - userLV：用户空间的大小，示例格式：vgpaas/20%VG
      - userPath：用户空间挂载路径，示例格式：/home/wqt-test
      - diskType：磁盘类型，目前只有evs、hdd和ssd三种格式
      - lvType：逻辑卷的类型，目前支持linear和striped两种，示例格式：striped
      - dockerThinpool：Docker盘的空间大小，示例格式：vgpaas/60%VG
      - kubernetesLV：Kubelet空间大小，示例格式：vgpaas/20%VG
    
    **约束限制**:
    不涉及
    **取值范围**:
    不涉及
    **默认取值**:
    不涉及
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].cceManaged
    optional    boolean    body    k8s及runtime所属存储空间。有且仅有一个group被设置为true，不填默认false。
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].name
    optional    string    body    storageGroups的名字，作为虚拟存储组的名字，因此各个group名字不能重复。
    > - 当cceManaged=ture时，name必须为：vgpass。
    > - 当数据盘作为临时存储卷时：name必须为：vg-everest-localvolume-ephemeral。
    > - 当数据盘作为持久存储卷时：name必须为：vg-everest-localvolume-persistent。
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].selectorNames.[N]
    optional    array<string>    body    **参数解释**：
    对应storageSelectors中的name，一个group可选择多个selector；但一个selector只能被一个group选择。
    **约束限制**：
    系统组件无法分别存储于系统盘与数据盘中，因此选择selector的type为system时，group只能选择一个selector。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.lvType
    optional    string    body    LVM写入模式：linear、striped。linear：线性模式；striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].virtualSpaces.[N].lvmConfig.path
    optional    string    body    磁盘挂载路径。仅在用户配置中生效。支持包含：数字、大小写字母、点、中划线、下划线的绝对路径。
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].virtualSpaces.[N].name
    optional    string    body    virtualSpace的名称，当前仅支持四种类型：share、kubernetes、runtime、user。
    - share：共享磁盘空间配置(取消runtime和kubernetes分区)，需配置lvmConfig；
    - kubernetes：k8s空间配置，需配置lvmConfig；
    - runtime：运行时空间配置，需配置runtimeConfig；
    - user：用户空间配置，需配置lvmConfig
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].virtualSpaces.[N].runtimeConfig.lvType
    optional    string    body    LVM写入模式：linear、striped。linear：线性模式；striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  --nodeList.[N].spec.volumeConfig.storage.storageGroups.[N].virtualSpaces.[N].size
    optional    string    body    **参数解释**：
    virtualSpace的大小，仅支持整数百分比。例如：90%。
    **约束限制**：
    - 同一StorageGroup内所有VirtualSpace的size之和≤100%
    - 单个VirtualSpace的size必须≥1%且≤100%
    **取值范围**：
    1% ~ 100%
    **默认取值**：
    不涉及
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.count
    optional    string    body    磁盘选择个数，不填则选择所有此类磁盘。
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.iops
    optional    string    body    匹配的磁盘iops大小，不填则无磁盘iops大小限制。当需要选择GPSSD2或ESSD2类型磁盘时，配置iops来准确选择磁盘。例如：3000.
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.metadataCmkid
    optional    string    body    加密磁盘的用户主密钥ID，长度为36字节的字符串。
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.metadataEncrypted
    optional    string    body    磁盘加密标识符，0代表不加密，1代表加密。
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.size
    optional    string    body    匹配的磁盘大小，不填则无磁盘大小限制。例如：100.
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.throughput
    optional    string    body    匹配的磁盘吞吐量大小，不填则无磁盘吞吐量大小限制。当需要选择GPSSD2类型磁盘时，配置throughput来准确选择磁盘。例如：125.
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].matchLabels.volumeType
    optional    string    body    **参数解释**：
    云硬盘类型，目前支持SSD、GPSSD、SAS、ESSD、SATA等，不填则无云硬盘类型限制。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].name
    optional    string    body    selector的名字，作为storageGroup中selectorNames的索引，因此各个selector间的名字不能重复。
  --nodeList.[N].spec.volumeConfig.storage.storageSelectors.[N].storageType
    optional    string    body    存储类型，当前仅支持evs（云硬盘）或local（本地盘）；local存储类型不支持磁盘选择，所有本地盘将被组成一个VG，因此也仅允许只有一个local类型的storageSelector。
  --nodeList.[N].spec.volumeConfig.volumeResetPolicy
    optional    string    body    **参数解释**：
    节点重置时磁盘数据的保留策略。
    不传或该字段为空时，默认使用reset_managed_volumes策略清空由CCE管理的数据盘。
    **约束限制**：
    当保留自定义挂载卷时，挂载到指定目录与作为持久存储卷的高级配置不允许修改。
    **取值范围**：
    - reset_managed_volumes：清空由CCE管理的数据盘。
    - retain_custom_volumes：保留用户自定义挂载卷（包括挂载到指定目录的卷和用作本地持久卷的卷），集群版本需为v1.29.15-r90、v1.30.14-r90、v1.31.14-r50、v1.32.13-r20、v1.33.12-r0、v1.34.8-r0、v1.35.5-r0、v1.36.1-r10或以上版本。
    
    **默认取值**：
    reset_managed_volumes
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCE AddNode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE AddNode/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "nodeList": [
      {
        "serverID": "string",
        "spec": {
          "extendParam": {
            "alpha": {
              "cce/NodeImageID": "string"
            }
          },
          "hostnameConfig": {
            "type": "privateIp"
          },
          "initializedConditions": [
            {}
          ],
          "k8sOptions": {
            "labels": {
              "{*}": "value"
            },
            "maxPods": 0,
            "nicMultiqueue": "string",
            "nicThreshold": "string",
            "taints": [
              {
                "effect": "NoSchedule",
                "key": "string",
                "value": "string"
              }
            ]
          },
          "lifecycle": {
            "postInstall": "string",
            "preInstall": "string",
            "waitPostInstallFinish": true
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
          "name": "string",
          "os": "string",
          "runtimeConfig": {
            "containerBaseSize": 0,
            "dockerBaseSize": 0,
            "runtime": {
              "name": "docker",
              "runtimeClass": "runc"
            }
          },
          "securityReinforcementType": "null",
          "serverConfig": {
            "rootVolume": {
              "cmkID": "string",
              "imageID": "string"
            },
            "userTags": [
              {
                "key": "string",
                "value": "string"
              }
            ]
          },
          "volumeConfig": {
            "lvmConfig": "string",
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
            "volumeResetPolicy": "reset_managed_volumes"
          }
        }
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCE AddNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobid
    string    **参数解释**：
    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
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
  "jobid": "2ec9b78d-9368-46f3-8f29-d1a95622a568"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
