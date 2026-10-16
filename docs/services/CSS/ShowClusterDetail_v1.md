# ShowClusterDetail

该接口用于查询并显示单个集群详情。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定查询集群ID。
```

## 请求示例

```bash
hcloud CSS ShowClusterDetail/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datastore.type
    string    引擎类型，目前只支持elasticsearch。
  datastore.version
    string    CSS集群引擎版本号。详细请参考CSS[支持的集群版本](css_03_0056.xml)。
  datastore.subVersion
    string    集群发布版本号。
  datastore.isEosCluster
    boolean    表示集群发布版本是否EOS。
  datastore.supportSecuritymode
    boolean    集群认证是否支持安全模式。
  instances.[N].status
    string    节点状态值。
    
    - 100：操作进行中，如创建中。
    - 200：可用。
    - 303：不可用，如创建失败。
  instances.[N].resourceId
    string    该实例对应的资源Id。
  instances.[N].type
    string    当前节点的类型。
  instances.[N].id
    string    实例ID。
  instances.[N].name
    string    实例名字。
  instances.[N].specCode
    string    节点规格名称。
  instances.[N].azCode
    string    节点所属AZ信息。
  instances.[N].ip
    string    实例ip信息。
  instances.[N].volume.type
    string    实例磁盘类型。
  instances.[N].volume.size
    integer    实例磁盘大小。
  instances.[N].volume.resourceIds.[N]
    array<string>    该实例拥有的磁盘对应的资源Id。
  instances.[N].subnetId
    string    当前节点所属子网ID。
  publicKibanaResp.eipSize
    integer    带宽大小。单位：Mbit/s
  publicKibanaResp.elbWhiteListResp.enableWhiteList
    boolean    是否开启kibana访问控制。
    - true: 开启访问控制。
    - false: 关闭访问控制
  publicKibanaResp.elbWhiteListResp.whiteList
    string    kibana公网访问白名单。
  publicKibanaResp.publicKibanaIp
    string    kibana访问IP。
  publicKibanaResp.bandwidthResourceId
    string    当前kibana公网对应的资源Id。
  elbWhiteList.enableWhiteList
    boolean    是否开启公网访问控制。
    - true: 开启公网访问控制。
    - false: 关闭公网访问控制。
  elbWhiteList.whiteList
    string    公网访问白名单。
  updated
    string    集群上次修改时间，格式为ISO8601： CCYY-MM-DDThh:mm:ss。
  name
    string    集群名称。
  publicIp
    string    公网IP信息。
  snapshotPolicy.backupEnable
    boolean    集群是否开启自动快照。
  snapshotPolicy.bakPeriod
    string    快照备份时间。
  snapshotPolicy.bakFrequency
    string    快照备份间隔。
  snapshotPolicy.bakKeepDay
    integer    快照备份保留个数。
  created
    string    集群创建时间，格式为ISO8601： CCYY-MM-DDThh:mm:ss。
  id
    string    集群ID。
  status
    string    集群状态值。
    
    - 100：操作进行中，如创建中。
    - 200：可用。
    - 303：不可用，如创建失败。
  endpoint
    string    用户VPC访问IP地址和端口号。
  vpcId
    string    VPC ID。
  subnetId
    string    子网ID。
  securityGroupId
    string    安全组ID。
  vpcepIp
    string    终端节点IP。
  vpcepIpv6Address
    string    终端节点IPv6。
  bandwidthSize
    integer    公网带宽大小。单位：Mbit/s
  httpsEnable
    boolean    通信加密状态。
    - false：未设置通信加密。
    - true：已设置通信加密。
  diskEncrypted
    boolean    磁盘是否加密。
    
    - true : 磁盘已加密。
    - false : 磁盘未加密。
  authorityEnable
    boolean    是否开启认证，取值范围为true或false。默认关闭认证功能。
    - true：表示集群开启认证。
    - false：表示集群不开启认证。
  backupAvailable
    boolean    快照是否开启。
    - true: 快照开启状态。
    - false: 快照关闭状态。
  actionProgress
    object    集群行为进度，显示创建或扩容进度的百分比。
  actions.[N]
    array<string>    集群当前行为。REBOOTING表示重启、GROWING表示扩容、RESTORING表示恢复集群、SNAPSHOTTING表示创建快照等。
  enterpriseProjectId
    string    集群所属的企业项目ID。
    
    如果集群所属用户没有开通企业项目，则不会返回该参数。
  tags.[N].key
    string    集群标签的key值。
  tags.[N].value
    string    集群标签的value值。
  failedReason.errorCode
    string    错误码。
    
    - CSS.6000：表示集群创建失败。
    - CSS.6001：表示集群扩容失败。
    - CSS.6002：表示集群重启失败。
    - CSS.6004：表示集群节点创建失败。
    - CSS.6005：表示服务初始化失败。
  failedReason.errorMsg
    string    详细错误信息。
  period
    boolean    是否为包周期集群。
    - "true" 表示是包周期计费的集群。
    - "false" 表示是按需计费的集群。
  bandwidthResourceId
    string    es公网访问的资源id
  ipv6Endpoint
    string    集群内网访问IPv6地址和端口号。
  supportVpcep
    boolean    当前集群是否支持开启终端节点服务。
  cmkId
    string    当前集群使用的磁盘加密密钥ID。
  orderId
    string    包周期集群的订单号。
  currentSubnetIds
    string    集群当前所有节点用到的子网，如果存在多个（最多支持两个），使用英文逗号隔开。
  desc
    string    集群描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actionProgress": {},
  "actions": [],
  "authorityEnable": true,
  "backupAvailable": true,
  "bandwidthSize": 0,
  "created": "2018-01-16T08:37:18",
  "datastore": {
    "supportSecuritymode": false,
    "type": "elasticsearch",
    "version": "x.x.x"
  },
  "diskEncrypted": false,
  "elbWhiteList": {
    "enableWhiteList": true,
    "whiteList": "10.10.10.10"
  },
  "endpoint": "192.168.0.x:9200",
  "enterpriseProjectId": "3e1c74a0-xxx-xxx-xxx-c6b9e46cf81b",
  "httpsEnable": true,
  "id": "5c77b71c-5b35-4f50-8984-76387e42451a",
  "instances": [
    {
      "azCode": "xx-xxx-xx",
      "id": "3c7fe582-a9f6-46fd-9d01-956bed4a8bbc",
      "ip": "192.168.0.x",
      "name": "ES-1-16-test17-ess-esn-1-1",
      "resourceId": "f0b26c12-eda7-4758-8b76-c891bd10abee",
      "specCode": "ess.spec-4u16g",
      "status": "200",
      "type": "ess",
      "volume": {
        "resourceIds": [
          "26c365a0-f114-4810-b3b1-b87c0ac077a6",
          "5f51a3e2-bb2b-47a2-9db2-5bc0eae84858",
          "a52cd442-f7d4-4efd-b191-4562f81d6912",
          "e2ba53da-56f2-4382-8a27-e90e4fa4d67e"
        ],
        "size": 40,
        "type": "COMMON"
      }
    }
  ],
  "name": "ES-1-16-test17",
  "period": false,
  "publicIp": "100.95.149.xx:9200",
  "publicKibanaResp": {
    "bandwidthResourceId": "7e340e9d-5b07-4bbf-9e0d-e31e06bb2765",
    "eipSize": 5,
    "elbWhiteListResp": {
      "enableWhiteList": true,
      "whiteList": "11.11.11.11"
    },
    "publicKibanaIp": "100.95.158.x"
  },
  "securityGroupId": "0347aabc-xxx-xxx-xxx-6b10a79701e2",
  "status": "200",
  "subnetId": "025d45f9-xxx-xxx-xxx-e852c6455a5e",
  "tags": [
    {
      "key": "k1",
      "value": "v1"
    }
  ],
  "updated": "2018-01-16T08:37:18",
  "vpcId": "07e7ab39-xxx-xxx-xxx-d3f28ea7f051",
  "vpcepIp": "192.168.0.203"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
