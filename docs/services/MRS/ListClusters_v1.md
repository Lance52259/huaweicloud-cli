# ListClusters

查看用户创建的集群列表信息。该接口不兼容Sahara。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/cluster_infos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --clusterName
    optional    string    query    集群名称。
  --clusterState
    optional    string    query    根据集群状态查询集群列表。
    - existing：查询现有集群列表，包括除“已删除”、包周期集群的“订单处理中”和“准备中”状态外的所有集群。
    - history：查询历史集群列表，包括所有“已删除”、删除集群失败、集群删除虚拟机失败、删除集群更新数据库失败等状态的集群。
    - starting：查询启动中的集群列表。
    - running：查询运行中的集群列表。
    - terminated：查询已删除的集群列表。
    - failed：查询失败的集群列表。
    - abnormal：查询异常的集群列表。
    - terminating：查询删除中的集群列表。
    - frozen：查询已冻结的集群列表。
    - scaling-out：查询扩容中的集群列表。
    - scaling-in：查询缩容中的集群列表。
  --currentPage
    optional    string    query    当前查询页码。
  --enterpriseProjectId
    optional    string    query    通过企业项目ID来搜索指定项目的集群。
    
    该参数默认设置为0，表示为default企业项目。
    
    获取方式请参见《企业管理API参考》的“查询企业项目列表”响应消息表“enterprise_project字段数据结构说明”的“id”。
  --pageSize
    optional    string    query    分页查询每页返回的最大集群数量。
    
    取值范围：[1～2147483646]
  --tags
    optional    string    query    可以通过集群的标签来搜索指定标签的集群，当指定多个tag进行查询时，标签之间是与的关系。
    
    - tags参数的格式为tags=k1*v1,k2*v2,k3*v3
    - 当标签的value为空时，格式为tags=k1,k2,k3*v3
```

## 请求示例

1. 执行 `hcloud MRS ListClusters/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS ListClusters/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "clusterName": "value",
    "clusterState": "value",
    "currentPage": "value",
    "enterpriseProjectId": "value",
    "pageSize": "value",
    "tags": "value"
  }
}
```

```bash
hcloud MRS ListClusters/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clusterTotal
    integer    集群列表总数。
  clusters.[N].clusterId
    string    集群ID。
  clusters.[N].clusterName
    string    集群名称。
  clusters.[N].totalNodeNum
    string    集群部署的节点总数。
  clusters.[N].clusterState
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
  clusters.[N].stageDesc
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
  clusters.[N].createAt
    string    集群创建时间，十位时间戳。
  clusters.[N].updateAt
    string    集群更新时间，十位时间戳。
  clusters.[N].chargingStartTime
    string    开始计费时间。
  clusters.[N].billingType
    string    集群计费模式。
  clusters.[N].dataCenter
    string    集群工作区域。
  clusters.[N].vpc
    string    VPC名称。
  clusters.[N].vpcId
    string    VPC ID。
  clusters.[N].duration
    string    集群购买时长。
  clusters.[N].fee
    string    创建集群所需费用，系统自动计算。
  clusters.[N].hadoopVersion
    string    Hadoop组件版本信息。
  clusters.[N].componentList.[N].componentId
    string    组件ID。
  clusters.[N].componentList.[N].componentName
    string    组件名称。
  clusters.[N].componentList.[N].componentVersion
    string    组件版本。
  clusters.[N].componentList.[N].componentDesc
    string    组件描述信息。
  clusters.[N].externalIp
    string    公网IP地址。
  clusters.[N].externalAlternateIp
    string    公网备用IP地址。
  clusters.[N].internalIp
    string    内网IP地址。
  clusters.[N].deploymentId
    string    集群部署ID。
  clusters.[N].remark
    string    集群备注信息。
  clusters.[N].orderId
    string    创建集群的订单号。
  clusters.[N].azId
    string    可用区域ID。
  clusters.[N].azName
    string    可用区域名称。
  clusters.[N].azCode
    string    可用区域英文名称
  clusters.[N].availabilityZoneId
    string    可用区域
  clusters.[N].instanceId
    string    实例ID。
  clusters.[N].vnc
    string    远程登录弹性云服务器的URI地址。
  clusters.[N].tenantId
    string    项目编号。
  clusters.[N].volumeSize
    integer    磁盘存储空间。
  clusters.[N].volumeType
    string    磁盘类型。
  clusters.[N].subnetId
    string    子网ID。
  clusters.[N].subnetName
    string    子网名称。
  clusters.[N].securityGroupsId
    string    安全组ID。
  clusters.[N].slaveSecurityGroupsId
    string    非Master节点的安全组id，当前一个MRS集群只会使用一个安全组，所以该字段已经废弃，从兼容性考虑，该字段会返回和securityGroupsId同样的值。
  clusters.[N].bootstrapScripts.[N].name
    string    引导操作脚本的名称，同一个集群的引导操作脚本名称不允许相同。
    
    只能由数字、英文字符、空格、中划线和下划线组成，且不能以空格开头。
    
    可输入的字符串长度为1～64个字符。
  clusters.[N].bootstrapScripts.[N].uri
    string    引导操作脚本的路径。设置为OBS桶的路径或虚拟机本地的路径。
    - OBS桶的路径：直接手动输入脚本路径。例如输入MRS提供的公共样例脚本路径。示例：s3a://bootstrap/presto/presto-install.sh，其中安装dualroles时，presto-install.sh脚本参数为dualroles, 安装worker时，presto-install.sh脚本参数为worker。根据Presto使用习惯，建议您在Active Master节点上安装dualroles，在Core节点上安装worker。
    - 虚拟机本地的路径：用户需要输入正确的脚本路径。脚本所在的路径必须以‘/’开头，以.sh结尾。
  clusters.[N].bootstrapScripts.[N].parameters
    string    引导操作脚本参数。
  clusters.[N].bootstrapScripts.[N].nodes.[N]
    array<string>    引导操作脚本所执行的节点类型，包含master、core和task三种类型。
    说明：节点类型必须为小写字母。
  clusters.[N].bootstrapScripts.[N].active_master
    boolean    引导操作脚本是否只运行在主Master节点上。
    缺省值为false，表示引导操作脚本可运行在所有Master节点上。
  clusters.[N].bootstrapScripts.[N].fail_action
    string    引导操作脚本执行失败后，是否继续执行后续脚本和创建集群。
    
    缺省值为errorout,表示终止操作。
    
    说明：
    建议您在调试阶段设置为“继续”，无论此引导操作是否执行成功，则集群都能继续安装和启动。
    
    枚举值：
    - continue：继续执行后续脚本。
    - errorout：终止操作。
  clusters.[N].bootstrapScripts.[N].before_component_start
    boolean    引导操作脚本执行的时间。目前支持“组件启动前”和“组件启动后”两种类型。
    缺省值为false，表示引导操作脚本在组件启动后执行。
  clusters.[N].bootstrapScripts.[N].start_time
    integer    单个引导操作脚本的执行时间。
  clusters.[N].bootstrapScripts.[N].state
    string    单个引导操作脚本的运行状态。 
    - PENDING
    - IN_PROGRESS
    - SUCCESS
    - FAILURE
  clusters.[N].bootstrapScripts.[N].action_stages.[N]
    array<string>    枚举值：
    - BEFORE_COMPONENT_FIRST_START: 组件首次启动后
    - AFTER_COMPONENT_FIRST_START: 组件首次启动前
    - BEFORE_SCALE_IN: 缩容前
    - AFTER_SCALE_IN: 缩容后
    - BEFORE_SCALE_OUT: 扩容前
    - AFTER_SCALE_OUT: 扩容后
  clusters.[N].safeMode
    integer    MRS集群运行模式。
    - 0：普通集群
    - 1：安全集群
  clusters.[N].clusterVersion
    string    集群版本。
  clusters.[N].nodePublicCertName
    string    密钥文件名称。
  clusters.[N].masterNodeIp
    string    Master节点IP。
  clusters.[N].privateIpFirst
    string    首选私有IP。
  clusters.[N].errorInfo
    string    错误信息。
  clusters.[N].tags
    string    标签信息
  clusters.[N].masterNodeNum
    string    集群部署的Master节点数量。
  clusters.[N].coreNodeNum
    string    集群部署的Core节点数量。
  clusters.[N].masterNodeSize
    string    Master节点的实例规格。
  clusters.[N].coreNodeSize
    string    Core节点的实例规格。
  clusters.[N].masterNodeProductId
    string    Master节点产品ID。
  clusters.[N].masterNodeSpecId
    string    Master节点规格ID。
  clusters.[N].coreNodeProductId
    string    Core节点产品ID。
  clusters.[N].coreNodeSpecId
    string    Core节点规格ID。
  clusters.[N].masterDataVolumeType
    string    Master节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
  clusters.[N].masterDataVolumeSize
    integer    Master节点数据磁盘存储空间。为增大数据存储容量，创建集群时可同时添加磁盘。
    取值范围：100GB～32000GB，传值只需填数字，不需要带单位GB。
  clusters.[N].masterDataVolumeCount
    integer    Master节点数据磁盘个数。
    取值只能是1
  clusters.[N].coreDataVolumeType
    string    Core节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
  clusters.[N].coreDataVolumeSize
    integer    Core节点数据磁盘存储空间。为增大数据存储容量，创建集群时可同时添加磁盘。
    取值范围：100GB～32000GB，传值只需填数字，不需要带单位GB。
  clusters.[N].coreDataVolumeCount
    integer    Core节点数据磁盘个数。
    取值范围：1～10
  clusters.[N].enterpriseProjectId
    string    企业项目ID。
  clusters.[N].isMrsManagerFinish
    boolean    表示集群创建过程中，MRS Manager是否安装完成。
    - true：安装完成
    - false：安装未完成
  clusters.[N].clusterType
    integer    集群类型。
  clusters.[N].logCollection
    integer    集群安装失败时，是否搜集日志。
    - 0：不收集
    - 1：收集
  clusters.[N].periodType
    integer    区分包周期，集群是包年还是包月。
    - 0：包月
    - 1：包年
  clusters.[N].scale
    string    集群节点的变更状态（扩容/缩容/变更规格）。当该参数取值为空时，表示集群节点没有进行变更操作。
    取值范围：
    - scaling-out：扩容中
    - scaling-in：缩容中
    - scaling-error：处于running状态，且上一次扩容/缩容/升级规格失败的集群
    - scaling-up：Master节点规格升级中
    - scaling_up_first：备Master节点规格升级中
    - scaled_up_first：备Master节点规格升级成功
    - scaled-up-success：Master节点规格升级成功
  clusters.[N].nodeGroups.[N].GroupName
    string    节点组名。
  clusters.[N].nodeGroups.[N].NodeNum
    integer    节点数量，取值范围0～500，Master节点和Core节点数量至少为1，Core与Task节点总数最大为500个。
  clusters.[N].nodeGroups.[N].NodeSize
    string    节点的实例规格。
  clusters.[N].nodeGroups.[N].NodeSpecId
    string    节点实例规格ID。
  clusters.[N].nodeGroups.[N].VmProductId
    string    节点虚拟机产品ID。
  clusters.[N].nodeGroups.[N].VmSpecCode
    string    节点虚拟机产品规格。
  clusters.[N].nodeGroups.[N].NodeProductId
    string    节点实例产品ID。
  clusters.[N].nodeGroups.[N].RootVolumeSize
    integer    节点系统盘大小，不可配置，默认为40GB。
  clusters.[N].nodeGroups.[N].RootVolumeProductId
    string    节点系统盘的产品ID。
  clusters.[N].nodeGroups.[N].RootVolumeType
    string    节点系统盘的类型。
  clusters.[N].nodeGroups.[N].RootVolumeResourceSpecCode
    string    节点系统盘产品规格。
  clusters.[N].nodeGroups.[N].RootVolumeResourceType
    string    节点系统盘产品类型。
  clusters.[N].nodeGroups.[N].DataVolumeType
    string    节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
    
    - SATA：普通IO
    - SAS：高IO
    - SSD：超高IO
  clusters.[N].nodeGroups.[N].DataVolumeCount
    integer    节点数据磁盘存储数目。
  clusters.[N].nodeGroups.[N].DataVolumeSize
    integer    节点数据磁盘存储大小。
  clusters.[N].nodeGroups.[N].DataVolumeProductId
    string    节点数据磁盘的产品ID。
  clusters.[N].nodeGroups.[N].DataVolumeResourceSpecCode
    string    节点数据磁盘的产品规格。
  clusters.[N].nodeGroups.[N].DataVolumeResourceType
    string    节点数据磁盘的产品类型。
  clusters.[N].taskNodeGroups.[N].GroupName
    string    节点组名。
  clusters.[N].taskNodeGroups.[N].NodeNum
    integer    节点数量，取值范围0～500，Master节点和Core节点数量至少为1，Core与Task节点总数最大为500个。
  clusters.[N].taskNodeGroups.[N].NodeSize
    string    节点的实例规格。
  clusters.[N].taskNodeGroups.[N].NodeSpecId
    string    节点实例规格ID。
  clusters.[N].taskNodeGroups.[N].VmProductId
    string    节点虚拟机产品ID。
  clusters.[N].taskNodeGroups.[N].VmSpecCode
    string    节点虚拟机产品规格。
  clusters.[N].taskNodeGroups.[N].NodeProductId
    string    节点实例产品ID。
  clusters.[N].taskNodeGroups.[N].RootVolumeSize
    integer    节点系统盘大小，不可配置，默认为40GB。
  clusters.[N].taskNodeGroups.[N].RootVolumeProductId
    string    节点系统盘的产品ID。
  clusters.[N].taskNodeGroups.[N].RootVolumeType
    string    节点系统盘的类型。
  clusters.[N].taskNodeGroups.[N].RootVolumeResourceSpecCode
    string    节点系统盘产品规格。
  clusters.[N].taskNodeGroups.[N].RootVolumeResourceType
    string    节点系统盘产品类型。
  clusters.[N].taskNodeGroups.[N].DataVolumeType
    string    节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
    
    - SATA：普通IO
    - SAS：高IO
    - SSD：超高IO
  clusters.[N].taskNodeGroups.[N].DataVolumeCount
    integer    节点数据磁盘存储数目。
  clusters.[N].taskNodeGroups.[N].DataVolumeSize
    integer    节点数据磁盘存储大小。
  clusters.[N].taskNodeGroups.[N].DataVolumeProductId
    string    节点数据磁盘的产品ID。
  clusters.[N].taskNodeGroups.[N].DataVolumeResourceSpecCode
    string    节点数据磁盘的产品规格。
  clusters.[N].taskNodeGroups.[N].DataVolumeResourceType
    string    节点数据磁盘的产品类型。
  clusters.[N].eipId
    string    集群弹性公网ip的唯一标识
  clusters.[N].eipAddress
    string    集群弹性公网ip的IPV4地址
  clusters.[N].eipv6Address
    string    集群弹性公网ip的IPV6地址，IPv4时无此字段。
  clusters.[N].azCategory
    integer    表示当前可用区的类型。
    - 0：大云主可用区
    - 21：本地可用区
    - 41：边缘可用区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clusterTotal": "1",
  "clusters": [
    {
      "azCode": null,
      "azId": null,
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
      "chargingStartTime": "1498273733",
      "clusterId": "bc134369-294c-42b7-a707-b2036ba38524",
      "clusterName": "mrs_D0zW",
      "clusterState": "terminated",
      "clusterType": "0",
      "clusterVersion": null,
      "componentList": [
        {
          "componentDesc": "A framework that allows for the distributed processing of large data sets across clusters.",
          "componentId": "MRS 3.1.0_001",
          "componentName": "Hadoop",
          "componentVersion": "3.1.1"
        },
        {
          "componentDesc": "A scalable, distributed database that supports structured data storage for large tables.",
          "componentId": "MRS 3.1.0_003",
          "componentName": "HBase",
          "componentVersion": "2.1.1"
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
        }
      ],
      "coreDataVolumeCount": "1",
      "coreDataVolumeSize": "100",
      "coreDataVolumeType": "SATA",
      "coreNodeNum": "3",
      "coreNodeProductId": null,
      "coreNodeSize": null,
      "coreNodeSpecId": null,
      "createAt": "1498272043",
      "dataCenter": "cn-north-1",
      "deploymentId": null,
      "duration": "0",
      "errorInfo": "",
      "externalAlternateIp": null,
      "externalIp": null,
      "fee": null,
      "hadoopVersion": null,
      "instanceId": null,
      "internalIp": null,
      "isMrsManagerFinish": false,
      "logCollection": "1",
      "masterDataVolumeCount": "1",
      "masterDataVolumeSize": "200",
      "masterDataVolumeType": "SATA",
      "masterNodeIp": "unknown",
      "masterNodeNum": "2",
      "masterNodeProductId": null,
      "masterNodeSize": null,
      "masterNodeSpecId": null,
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
      "nodePublicCertName": null,
      "orderId": null,
      "periodType": "0",
      "privateIpFirst": null,
      "remark": "",
      "safeMode": "0",
      "securityGroupsId": null,
      "slaveSecurityGroupsId": null,
      "stageDesc": "Installing MRS Manager",
      "subnetId": null,
      "subnetName": null,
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
      "tenantId": null,
      "updateAt": "1498636753",
      "vnc": "v2/5a3314075bfa49b9ae360f4ecd333695/servers/e2cda891-232e-4703-995e-3b1406add01d/action",
      "volumeSize": "0",
      "volumeType": null,
      "vpc": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
