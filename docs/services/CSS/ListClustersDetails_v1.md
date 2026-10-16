# ListClustersDetails

该接口用于查询并显示集群列表以及集群的状态。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastoreType
    optional    string    query    指定查询的集群引擎类型。
  --limit
    optional    integer    query    指定查询个数，默认值为10，即一次查询10个集群信息。
  --offset
    optional    integer    query    指定查询起始值，默认值为1，即从第1个集群开始查询。
```

## 请求示例

```bash
hcloud CSS ListClustersDetails/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  totalSize
    integer    集群个数。
  clusters.[N].datastore.type
    string    引擎类型，目前只支持elasticsearch。
  clusters.[N].datastore.version
    string    CSS集群引擎版本号。详细请参考CSS[支持的集群版本](css_03_0056.xml)。
  clusters.[N].datastore.supportSecuritymode
    boolean    是否支持安全模式
  clusters.[N].datastore.subVersion
    string    集群发布版本号。
  clusters.[N].datastore.isEosCluster
    boolean    表示集群发布版本是否EOS。
  clusters.[N].snapshotPolicy.backupEnable
    boolean    集群是否开启自动快照。
  clusters.[N].snapshotPolicy.bakPeriod
    string    快照备份时间。
  clusters.[N].snapshotPolicy.bakFrequency
    string    快照备份间隔。
  clusters.[N].snapshotPolicy.bakKeepDay
    integer    快照备份保留个数。
  clusters.[N].instances.[N].status
    string    节点状态值。
    
    - 100：创建中。
    - 200：可用。
    - 303：不可用，如创建失败。
  clusters.[N].instances.[N].type
    string    当前节点的类型。
  clusters.[N].instances.[N].id
    string    实例ID。
  clusters.[N].instances.[N].name
    string    实例名字。
  clusters.[N].instances.[N].specCode
    string    节点规格名称。
  clusters.[N].instances.[N].azCode
    string    节点所属AZ信息。
  clusters.[N].instances.[N].ip
    string    实例ip信息。
  clusters.[N].instances.[N].volume.type
    string    实例磁盘类型。
  clusters.[N].instances.[N].volume.size
    integer    实例磁盘大小。
  clusters.[N].instances.[N].volume.resourceIds.[N]
    array<string>    该实例拥有的磁盘对应的资源Id。
  clusters.[N].instances.[N].resourceId
    string    该实例对应的资源Id。
  clusters.[N].instances.[N].subnetId
    string    集群当前节点所属子网ID。
  clusters.[N].publicKibanaResp.eipSize
    integer    带宽大小。单位：Mbit/s
  clusters.[N].publicKibanaResp.elbWhiteListResp.enableWhiteList
    boolean    是否开启kibana访问控制。
    - true: 开启访问控制。
    - false: 关闭访问控制
  clusters.[N].publicKibanaResp.elbWhiteListResp.whiteList
    string    kibana公网访问白名单。
  clusters.[N].publicKibanaResp.publicKibanaIp
    string    kibana访问IP。
  clusters.[N].publicKibanaResp.bandwidthResourceId
    string    当前kibana公网对应的资源Id。
  clusters.[N].elbWhiteList.enableWhiteList
    boolean    是否开启公网访问控制。
    - true: 开启公网访问控制。
    - false: 关闭公网访问控制。
  clusters.[N].elbWhiteList.whiteList
    string    公网访问白名单。
  clusters.[N].updated
    string    集群上次修改时间，格式为ISO8601： CCYY-MM-DDThh:mm:ss。
  clusters.[N].name
    string    集群名称。
  clusters.[N].publicIp
    string    公网IP信息。
  clusters.[N].created
    string    集群创建时间，格式为ISO8601：CCYY-MM-DDThh:mm:ss。
    
    返回的集群列表信息按照创建时间降序排序，即创建时间最新的集群排在最前。
  clusters.[N].id
    string    集群ID。
  clusters.[N].status
    string    集群状态值。
    
    - 100：创建中。
    - 200：可用。
    - 303：不可用，如创建失败。
  clusters.[N].endpoint
    string    用户VPC访问IP地址和端口号。
  clusters.[N].vpcId
    string    VPC ID。
  clusters.[N].subnetId
    string    子网ID。
  clusters.[N].securityGroupId
    string    安全组ID。
  clusters.[N].bandwidthSize
    integer    公网带宽大小。单位：Mbit/s
  clusters.[N].httpsEnable
    boolean    通信加密状态。
    - false：未设置通信加密。
    - true：已设置通信加密。
  clusters.[N].authorityEnable
    boolean    是否开启认证。
    - true：表示集群开启认证。
    - false：表示集群不开启认证。
  clusters.[N].diskEncrypted
    boolean    磁盘是否加密。
    
    - true : 磁盘已加密。
    - false : 磁盘未加密。
  clusters.[N].backupAvailable
    boolean    快照是否开启。
    - true: 快照开启状态。
    - false: 快照关闭状态。
  clusters.[N].actionProgress
    object    集群行为进度，显示创建或扩容进度的百分比等。CREATING表示创建的百分比。
  clusters.[N].actions.[N]
    array<string>    集群当前行为。REBOOTING表示重启、GROWING表示扩容、RESTORING表示恢复集群、SNAPSHOTTING表示创建快照等。
  clusters.[N].enterpriseProjectId
    string    集群所属的企业项目ID。
    如果集群所属用户没有开通企业项目，则不会返回该参数。
  clusters.[N].tags.[N].key
    string    集群标签的key值。
  clusters.[N].tags.[N].value
    string    集群标签的value值。
  clusters.[N].failedReason.errorCode
    string    错误码。
    
    - CSS.6000：表示集群创建失败。
    - CSS.6001：表示集群扩容失败。
    - CSS.6002：表示集群重启失败。
    - CSS.6004：表示集群节点创建失败。
    - CSS.6005：表示服务初始化失败。
  clusters.[N].failedReason.errorMsg
    string    详细错误信息。
  clusters.[N].period
    boolean    是否为包周期集群。
    - "true" 表示是包周期计费的集群。
    - "false" 表示是按需计费的集群。
  clusters.[N].bandwidthResourceId
    string    es公网访问的资源id。
  clusters.[N].ipv6Endpoint
    string    集群内网访问IPv6地址和端口号。
  clusters.[N].cmkId
    string    当前集群使用的磁盘加密密钥ID。
  clusters.[N].currentSubnetIds
    string    集群节点的当前子网。
  clusters.[N].desc
    string    集群描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
