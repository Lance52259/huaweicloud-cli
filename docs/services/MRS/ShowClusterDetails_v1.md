# ShowClusterDetails

查看指定集群的详细信息。该接口不兼容Sahara。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/cluster_infos/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
```

## 请求示例

```bash
hcloud MRS ShowClusterDetails/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster.clusterId
    string    集群ID。
  cluster.clusterName
    string    集群名称。
  cluster.totalNodeNum
    string    集群部署的节点总数。
  cluster.clusterState
    string    集群状态，包括：
    - starting：启动中的集群。
    - running：运行中的集群。
    - terminated：已删除的集群。
    - failed：失败的集群。
    - abnormal：异常的集群。
    - terminating：删除中的集群。
    - frozen：已冻结的集群。
    - scaling-out：扩容中的集群。
    - scaling-in：缩容中的集群。
  cluster.stageDesc
    string    集群进度描述。
    
    安装集群进度包括：
    - Verifying cluster parameters：校验集群参数中
    - Applying for cluster resources：申请集群资源中
    - Creating VM：创建虚拟机中
    - Initializing VM：初始化虚拟机中
    - Installing MRS Manager：安装MRS Manager中
    - Deploying cluster：部署集群中
    - Cluster installation failed：集群安装失败
    
    扩容集群进度包括：
    - Preparing for cluster expansion：准备扩容中
    - Creating VM：创建虚拟机中
    - Initializing VM：初始化虚拟机中
    - Adding node to the cluster：节点加入集群中
    - Cluster expansion failed：集群扩容失败
    
    缩容集群进度包括：
    - Preparing for cluster shrink：正在准备缩容
    - Decommissioning instance：实例退服中
    - Deleting VM：删除虚拟机中
    - Deleting node from the cluster：从集群删除节点中
    - Cluster shrink failed：集群缩容失败
    集群安装、扩容、缩容失败，stageDesc会显示失败的原因。
  cluster.createAt
    string    集群创建时间，十位时间戳。
  cluster.updateAt
    string    集群更新时间，十位时间戳。
  cluster.chargingStartTime
    string    开始计费时间。
  cluster.billingType
    string    集群计费模式。
  cluster.dataCenter
    string    集群工作区域。
  cluster.vpc
    string    VPC名称。
  cluster.vpcId
    string    VPC ID。
  cluster.duration
    string    集群购买时长。
  cluster.fee
    string    创建集群所需费用，系统自动计算。
  cluster.hadoopVersion
    string    Hadoop组件版本信息。
  cluster.componentList.[N].componentId
    string    组件ID。
  cluster.componentList.[N].componentName
    string    组件名称。
  cluster.componentList.[N].componentVersion
    string    组件版本。
  cluster.componentList.[N].componentDesc
    string    组件描述信息。
  cluster.externalIp
    string    公网IP地址。
  cluster.externalAlternateIp
    string    公网备用IP地址。
  cluster.internalIp
    string    内网IP地址。
  cluster.deploymentId
    string    集群部署ID。
  cluster.remark
    string    集群备注信息。
  cluster.orderId
    string    创建集群的订单号。
  cluster.azId
    string    可用区域ID。
  cluster.azName
    string    可用区域名称。
  cluster.azCode
    string    可用区域英文名称
  cluster.availabilityZoneId
    string    可用区域
  cluster.instanceId
    string    实例ID。
  cluster.vnc
    string    远程登录弹性云服务器的URI地址。
  cluster.tenantId
    string    项目编号。
  cluster.volumeSize
    integer    磁盘存储空间。
  cluster.volumeType
    string    磁盘类型。
  cluster.subnetId
    string    子网ID。
  cluster.subnetName
    string    子网名称。
  cluster.securityGroupsId
    string    安全组ID。
  cluster.slaveSecurityGroupsId
    string    非Master节点的安全组id，当前一个MRS集群只会使用一个安全组，所以该字段已经废弃，从兼容性考虑，该字段会返回和securityGroupsId同样的值。
  cluster.bootstrapScripts.[N].name
    string    引导操作脚本的名称，同一个集群的引导操作脚本名称不允许相同。
    
    只能由数字、英文字符、空格、中划线和下划线组成，且不能以空格开头。
    
    可输入的字符串长度为1～64个字符。
  cluster.bootstrapScripts.[N].uri
    string    引导操作脚本的路径。设置为OBS桶的路径或虚拟机本地的路径。
    - OBS桶的路径：直接手动输入脚本路径。例如输入MRS提供的公共样例脚本路径。示例：s3a://bootstrap/presto/presto-install.sh，其中安装dualroles时，presto-install.sh脚本参数为dualroles, 安装worker时，presto-install.sh脚本参数为worker。根据Presto使用习惯，建议您在Active Master节点上安装dualroles，在Core节点上安装worker。
    - 虚拟机本地的路径：用户需要输入正确的脚本路径。脚本所在的路径必须以‘/’开头，以.sh结尾。
  cluster.bootstrapScripts.[N].parameters
    string    引导操作脚本参数。
  cluster.bootstrapScripts.[N].nodes.[N]
    array<string>    引导操作脚本所执行的节点类型，包含master、core和task三种类型。
    说明：节点类型必须为小写字母。
  cluster.bootstrapScripts.[N].active_master
    boolean    引导操作脚本是否只运行在主Master节点上。
    缺省值为false，表示引导操作脚本可运行在所有Master节点上。
  cluster.bootstrapScripts.[N].fail_action
    string    引导操作脚本执行失败后，是否继续执行后续脚本和创建集群。
    
    缺省值为errorout,表示终止操作。
    
    说明：
    建议您在调试阶段设置为“继续”，无论此引导操作是否执行成功，则集群都能继续安装和启动。
    
    枚举值：
    - continue：继续执行后续脚本。
    - errorout：终止操作。
  cluster.bootstrapScripts.[N].before_component_start
    boolean    引导操作脚本执行的时间。目前支持“组件启动前”和“组件启动后”两种类型。
    缺省值为false，表示引导操作脚本在组件启动后执行。
  cluster.bootstrapScripts.[N].start_time
    integer    单个引导操作脚本的执行时间。
  cluster.bootstrapScripts.[N].state
    string    单个引导操作脚本的运行状态。 
    - PENDING
    - IN_PROGRESS
    - SUCCESS
    - FAILURE
  cluster.bootstrapScripts.[N].action_stages.[N]
    array<string>    枚举值：
    - BEFORE_COMPONENT_FIRST_START: 组件首次启动后
    - AFTER_COMPONENT_FIRST_START: 组件首次启动前
    - BEFORE_SCALE_IN: 缩容前
    - AFTER_SCALE_IN: 缩容后
    - BEFORE_SCALE_OUT: 扩容前
    - AFTER_SCALE_OUT: 扩容后
  cluster.safeMode
    integer    MRS集群运行模式。
    - 0：普通集群
    - 1：安全集群
  cluster.clusterVersion
    string    集群版本。
  cluster.nodePublicCertName
    string    密钥文件名称。
  cluster.masterNodeIp
    string    Master节点IP。
  cluster.privateIpFirst
    string    首选私有IP。
  cluster.errorInfo
    string    错误信息。
  cluster.tags
    string    标签信息
  cluster.masterNodeNum
    string    集群部署的Master节点数量。
  cluster.coreNodeNum
    string    集群部署的Core节点数量。
  cluster.masterNodeSize
    string    Master节点的实例规格。
  cluster.coreNodeSize
    string    Core节点的实例规格。
  cluster.masterNodeProductId
    string    Master节点产品ID。
  cluster.masterNodeSpecId
    string    Master节点规格ID。
  cluster.coreNodeProductId
    string    Core节点产品ID。
  cluster.coreNodeSpecId
    string    Core节点规格ID。
  cluster.masterDataVolumeType
    string    Master节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
  cluster.masterDataVolumeSize
    integer    Master节点数据磁盘存储空间。为增大数据存储容量，创建集群时可同时添加磁盘。
    取值范围：100GB～32000GB，传值只需填数字，不需要带单位GB。
  cluster.masterDataVolumeCount
    integer    Master节点数据磁盘个数。
    取值只能是1
  cluster.coreDataVolumeType
    string    Core节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
  cluster.coreDataVolumeSize
    integer    Core节点数据磁盘存储空间。为增大数据存储容量，创建集群时可同时添加磁盘。
    取值范围：100GB～32000GB，传值只需填数字，不需要带单位GB。
  cluster.coreDataVolumeCount
    integer    Core节点数据磁盘个数。
    取值范围：1～10
  cluster.enterpriseProjectId
    string    企业项目ID。
  cluster.isMrsManagerFinish
    boolean    表示集群创建过程中，MRS Manager是否安装完成。
    - true：安装完成
    - false：安装未完成
  cluster.clusterType
    integer    集群类型。
  cluster.logCollection
    integer    集群安装失败时，是否搜集日志。
    - 0：不收集
    - 1：收集
  cluster.periodType
    integer    区分包周期，集群是包年还是包月。
    - 0：包月
    - 1：包年
  cluster.scale
    string    集群节点的变更状态（扩容/缩容/变更规格）。当该参数取值为空时，表示集群节点没有进行变更操作。
    取值范围：
    - scaling-out：扩容中
    - scaling-in：缩容中
    - scaling-error：处于running状态，且上一次扩容/缩容/升级规格失败的集群
    - scaling-up：Master节点规格升级中
    - scaling_up_first：备Master节点规格升级中
    - scaled_up_first：备Master节点规格升级成功
    - scaled-up-success：Master节点规格升级成功
  cluster.nodeGroups.[N].GroupName
    string    节点组名。
  cluster.nodeGroups.[N].NodeNum
    integer    节点数量，取值范围0～500，Master节点和Core节点数量至少为1，Core与Task节点总数最大为500个。
  cluster.nodeGroups.[N].NodeSize
    string    节点的实例规格。
  cluster.nodeGroups.[N].NodeSpecId
    string    节点实例规格ID。
  cluster.nodeGroups.[N].VmProductId
    string    节点虚拟机产品ID。
  cluster.nodeGroups.[N].VmSpecCode
    string    节点虚拟机产品规格。
  cluster.nodeGroups.[N].NodeProductId
    string    节点实例产品ID。
  cluster.nodeGroups.[N].RootVolumeSize
    integer    节点系统盘大小，不可配置，默认为40GB。
  cluster.nodeGroups.[N].RootVolumeProductId
    string    节点系统盘的产品ID。
  cluster.nodeGroups.[N].RootVolumeType
    string    节点系统盘的类型。
  cluster.nodeGroups.[N].RootVolumeResourceSpecCode
    string    节点系统盘产品规格。
  cluster.nodeGroups.[N].RootVolumeResourceType
    string    节点系统盘产品类型。
  cluster.nodeGroups.[N].DataVolumeType
    string    节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
    
    - SATA：普通IO
    - SAS：高IO
    - SSD：超高IO
  cluster.nodeGroups.[N].DataVolumeCount
    integer    节点数据磁盘存储数目。
  cluster.nodeGroups.[N].DataVolumeSize
    integer    节点数据磁盘存储大小。
  cluster.nodeGroups.[N].DataVolumeProductId
    string    节点数据磁盘的产品ID。
  cluster.nodeGroups.[N].DataVolumeResourceSpecCode
    string    节点数据磁盘的产品规格。
  cluster.nodeGroups.[N].DataVolumeResourceType
    string    节点数据磁盘的产品类型。
  cluster.taskNodeGroups.[N].GroupName
    string    节点组名。
  cluster.taskNodeGroups.[N].NodeNum
    integer    节点数量，取值范围0～500，Master节点和Core节点数量至少为1，Core与Task节点总数最大为500个。
  cluster.taskNodeGroups.[N].NodeSize
    string    节点的实例规格。
  cluster.taskNodeGroups.[N].NodeSpecId
    string    节点实例规格ID。
  cluster.taskNodeGroups.[N].VmProductId
    string    节点虚拟机产品ID。
  cluster.taskNodeGroups.[N].VmSpecCode
    string    节点虚拟机产品规格。
  cluster.taskNodeGroups.[N].NodeProductId
    string    节点实例产品ID。
  cluster.taskNodeGroups.[N].RootVolumeSize
    integer    节点系统盘大小，不可配置，默认为40GB。
  cluster.taskNodeGroups.[N].RootVolumeProductId
    string    节点系统盘的产品ID。
  cluster.taskNodeGroups.[N].RootVolumeType
    string    节点系统盘的类型。
  cluster.taskNodeGroups.[N].RootVolumeResourceSpecCode
    string    节点系统盘产品规格。
  cluster.taskNodeGroups.[N].RootVolumeResourceType
    string    节点系统盘产品类型。
  cluster.taskNodeGroups.[N].DataVolumeType
    string    节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
    
    - SATA：普通IO
    - SAS：高IO
    - SSD：超高IO
  cluster.taskNodeGroups.[N].DataVolumeCount
    integer    节点数据磁盘存储数目。
  cluster.taskNodeGroups.[N].DataVolumeSize
    integer    节点数据磁盘存储大小。
  cluster.taskNodeGroups.[N].DataVolumeProductId
    string    节点数据磁盘的产品ID。
  cluster.taskNodeGroups.[N].DataVolumeResourceSpecCode
    string    节点数据磁盘的产品规格。
  cluster.taskNodeGroups.[N].DataVolumeResourceType
    string    节点数据磁盘的产品类型。
  cluster.eipId
    string    集群弹性公网ip的唯一标识
  cluster.eipAddress
    string    集群弹性公网ip的IPV4地址
  cluster.eipv6Address
    string    集群弹性公网ip的IPV6地址，IPv4时无此字段。
  cluster.azCategory
    integer    表示当前可用区的类型。
    - 0：大云主可用区
    - 21：本地可用区
    - 41：边缘可用区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster": {
    "azId": "null",
    "azName": "az1.dc1",
    "billingType": "Metered",
    "bootstrapScripts": [
      {
        "action_stages": [
          "AFTER_SCALE_IN",
          "AFTER_SCALE_OUT"
        ],
        "active_master": true,
        "before_component_start": true,
        "fail_action": "errorout",
        "name": "test1-success",
        "nodes": [
          "master",
          "core"
        ],
        "parameters": "",
        "start_time": 1527681083,
        "state": "SUCCESS",
        "uri": "s3a://bootscript/script/simple/basic_success.sh"
      }
    ],
    "clusterId": "bdb064ff-2855-4624-90d5-e9a6376abd6e",
    "clusterName": "c17022001",
    "clusterState": "scaling-in",
    "clusterType": "",
    "clusterVersion": "MRS 2.1.0",
    "componentList": [
      {
        "componentDesc": "A framework that allows for the distributed processing of large data sets across clusters.",
        "componentId": "MRS 3.1.0_001",
        "componentName": "Hadoop",
        "componentVersion": "3.1.1"
      },
      {
        "componentDesc": "A fast and general engine for large-scale data processing.",
        "componentId": "MRS 3.1.0_002",
        "componentName": "Spark",
        "componentVersion": "2.3.2"
      },
      {
        "componentDesc": "A data warehouse infrastructure that provides data summarization and ad hoc querying.",
        "componentId": "MRS 3.1.0_004",
        "componentName": "Hive",
        "componentVersion": "3.1.0"
      },
      {
        "componentDesc": "A scalable, distributed database that supports structured data storage for large tables.",
        "componentId": "MRS 3.1.0_003",
        "componentName": "HBase",
        "componentVersion": "2.1.1"
      }
    ],
    "coreDataVolumeCount": "1",
    "coreDataVolumeSize": "100",
    "coreDataVolumeType": "SATA",
    "coreNodeNum": "3",
    "coreNodeProductId": "dc970349d128460e960a0c2b826c427c",
    "coreNodeSize": "s1.xlarge.linux.bigdata",
    "coreNodeSpecId": "cdc6035a249a40249312f5ef72a23cd7",
    "createAt": "1487570757",
    "dataCenter": "cn-north-1",
    "deploymentId": "4ac46ca7-a488-4b91-82c2-e4d7aa9c40c2",
    "duration": "0",
    "eipAddress": "100.XXX.XXX.XXX",
    "eipId": "b16dd5eb-5e5b-486a-906a-2e8f6e814a7a",
    "eipv6Address": "2403:XXXX:XXXX::XXXX:XXXX",
    "errorInfo": null,
    "externalAlternateIp": "100.XXX.XXX.XXX",
    "externalIp": "100.XXX.XXX.XXX",
    "fee": "0",
    "hadoopVersion": "",
    "instanceId": "4ac46ca7-a488-4b91-82c2-e4d7aa9c40c2",
    "internalIp": "192.XXX.XXX.XXX",
    "isMrsManagerFinish": false,
    "logCollection": "1",
    "masterDataVolumeCount": "1",
    "masterDataVolumeSize": "200",
    "masterDataVolumeType": "SATA",
    "masterNodeIp": "192.XXX.XXX.XXX",
    "masterNodeNum": "2",
    "masterNodeProductId": "b35cf2d2348a445ca74b32289a160882",
    "masterNodeSize": "s3.2xlarge.2.linux.bigdata",
    "masterNodeSpecId": "8ab05e503b4c42abb304e2489560063b",
    "nodeGroups": [
      {
        "DataVolumeCount": "1",
        "DataVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
        "DataVolumeResourceSpecCode": "",
        "DataVolumeResourceType": "",
        "DataVolumeSize": "100",
        "DataVolumeType": "SATA",
        "GroupName": "master_node_default_group",
        "NodeNum": "1",
        "NodeProductId": "dc970349d128460e960a0c2b826c427c",
        "NodeSize": "s3.xlarge.2.linux.bigdata",
        "NodeSpecId": "cdc6035a249a40249312f5ef72a23cd7",
        "RootVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
        "RootVolumeResourceSpecCode": "",
        "RootVolumeResourceType": "",
        "RootVolumeSize": "40",
        "RootVolumeType": "SATA",
        "VmProductId": "",
        "VmSpecCode": null
      },
      {
        "DataVolumeCount": "1",
        "DataVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
        "DataVolumeResourceSpecCode": "",
        "DataVolumeResourceType": "",
        "DataVolumeSize": "100",
        "DataVolumeType": "SATA",
        "GroupName": "core_node_analysis_group",
        "NodeNum": "1",
        "NodeProductId": "dc970349d128460e960a0c2b826c427c",
        "NodeSize": "s3.xlarge.2.linux.bigdata",
        "NodeSpecId": "cdc6035a249a40249312f5ef72a23cd7",
        "RootVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
        "RootVolumeResourceSpecCode": "",
        "RootVolumeResourceType": "",
        "RootVolumeSize": "40",
        "RootVolumeType": "SATA",
        "VmProductId": "",
        "VmSpecCode": null
      },
      {
        "DataVolumeCount": "1",
        "DataVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
        "DataVolumeResourceSpecCode": "",
        "DataVolumeResourceType": "",
        "DataVolumeSize": "100",
        "DataVolumeType": "SATA",
        "GroupName": "task_node_analysis_group",
        "NodeNum": "1",
        "NodeProductId": "dc970349d128460e960a0c2b826c427c",
        "NodeSize": "s3.xlarge.2.linux.bigdata",
        "NodeSpecId": "cdc6035a249a40249312f5ef72a23cd7",
        "RootVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
        "RootVolumeResourceSpecCode": "",
        "RootVolumeResourceType": "",
        "RootVolumeSize": "40",
        "RootVolumeType": "SATA",
        "VmProductId": "",
        "VmSpecCode": null
      }
    ],
    "nodePublicCertName": "myp",
    "orderId": "null",
    "periodType": "0",
    "privateIpFirst": "192.XXX.XXX.XXX",
    "remark": "",
    "safeMode": "1",
    "securityGroupsId": "930e34e2-195d-401f-af07-0b64ea6603f8",
    "slaveSecurityGroupsId": "2ef3343e-3477-4a0d-80fe-4d874e4f81b8",
    "stageDesc": "Installing MRS Manager",
    "subnetId": "6b96eec3-4f8d-4c83-93e2-6ec625001d7c",
    "subnetName": "subnet-ftest",
    "tags": "k1=v1,k2=v2,k3=v3",
    "taskNodeGroups": [
      {
        "DataVolumeCount": "1",
        "DataVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
        "DataVolumeResourceSpecCode": "",
        "DataVolumeResourceType": "",
        "DataVolumeSize": "100",
        "DataVolumeType": "SATA",
        "GroupName": "task_node_default_group",
        "NodeNum": "1",
        "NodeProductId": "dc970349d128460e960a0c2b826c427c",
        "NodeSize": "s3.xlarge.2.linux.bigdata",
        "NodeSpecId": "cdc6035a249a40249312f5ef72a23cd7",
        "RootVolumeProductId": "16c1dcf0897249758b1ec276d06e0572",
        "RootVolumeResourceSpecCode": "",
        "RootVolumeResourceType": "",
        "RootVolumeSize": "40",
        "RootVolumeType": "SATA",
        "VmProductId": "",
        "VmSpecCode": null
      }
    ],
    "tenantId": "3f99e3319a8943ceb15c584f3325d064",
    "updateAt": "1487668974",
    "vnc": null,
    "volumeSize": "100",
    "volumeType": "SATA",
    "vpc": "vpc-autotest",
    "vpcId": "e2978efd-ca12-4058-9332-1ca0bfbab592"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
