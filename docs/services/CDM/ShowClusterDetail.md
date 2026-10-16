# ShowClusterDetail

查询集群详情接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/clusters/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
```

## 请求示例

```bash
hcloud CDM ShowClusterDetail --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publicEndpoint
    string    集群绑定的EIP
  instances.[N].flavor.id
    string    节点虚拟机的规格ID。
  instances.[N].flavor.links.[N].rel
    string    关系
  instances.[N].flavor.links.[N].href
    string    链接地址
  instances.[N].volume.type
    string    节点的磁盘类型，只支持本地磁盘
  instances.[N].volume.size
    integer    节点磁盘大小，单位G。
  instances.[N].status
    string    节点状态：
    - 100：创建中。
    - 200：正常。
    - 300：失败。
    - 303：创建失败。
    - 400：已删除。
    - 800：冻结。
  instances.[N].actions.[N]
    array<string>    节点操作状态列表：
    - REBOOTING：重启中。
    - RESTORING：恢复中。
    - REBOOT_FAILURE：重启失败。
  instances.[N].type
    string    节点类型，只支持一种类型“cdm”。
  instances.[N].id
    string    节点的虚拟机ID。
  instances.[N].name
    string    节点的虚拟机名称。
  instances.[N].isFrozen
    string    节点是否冻结：0：否。1：是。
  instances.[N].components
    string    组件
  instances.[N].config_status
    string    节点配置状态（查询集群列表时为null）：
    - In-Sync：配置已同步。
    - Applying：配置中。
    - Sync-Failure：配置失败。
  instances.[N].role
    string    实例角色
  instances.[N].group
    string    分组
  instances.[N].links.[N].rel
    string    关系
  instances.[N].links.[N].href
    string    链接地址
  instances.[N].paramsGroupId
    string    组件分组id
  instances.[N].publicIp
    string    公网ip
  instances.[N].manageIp
    string    管理ip
  instances.[N].trafficIp
    string    流量ip
  instances.[N].shard_id
    string    分片id
  instances.[N].manage_fix_ip
    string    管理修复ip
  instances.[N].private_ip
    string    私有ip
  instances.[N].internal_ip
    string    内部ip
  instances.[N].resource.[N].resource_id
    string    资源id
  instances.[N].resource.[N].resource_type
    string    资源类型：server(服务器)
  security_group_id
    string    安全组id
  subnet_id
    string    子网id
  vpc_id
    string    虚拟私有云ID
  customerConfig.failureRemind
    string    失败提醒。
  customerConfig.clusterName
    string    集群类型。
  customerConfig.serviceProvider
    string    服务提供
  customerConfig.localDisk
    string    是否本地磁盘。
  customerConfig.ssl
    string    是否使用ssl。
  customerConfig.createFrom
    string    创建来源
  customerConfig.resourceId
    string    资源ID
  customerConfig.flavorType
    string    规格类型
  customerConfig.workSpaceId
    string    工作空间ID
  customerConfig.trial
    string    适用
  datastore.type
    string    类型，一般为cdm。
  datastore.version
    string    集群版本。
  isAutoOff
    boolean    自动关机
  publicEndpointDomainName
    string    集群绑定的EIP域名
  bakExpectedStartTime
    string    开始时间
  bakKeepDay
    integer    保留时间
  maintainWindow.day
    string    周几
  maintainWindow.startTime
    string    开始时间。
  maintainWindow.endTime
    string    结束时间。
  recentEvent
    integer    事件数
  flavorName
    string    规格名称
  azName
    string    az名称
  endpointDomainName
    string    对端域名
  publicEndpointStatus.status
    string    状态
  publicEndpointStatus.errorMessage
    string    错误信息
  isScheduleBootOff
    boolean    选择是否启用定时开关机功能。定时开关机功能和自动关机功能不可同时开启
  namespace
    string    命名空间
  eipId
    string    弹性ip id
  failedReasons.CREATE_FAILED.errorCode
    string    错误码
  failedReasons.CREATE_FAILED.errorMsg
    string    失败原因
  dbuser
    string    数据库用户
  links.[N].rel
    string    关系
  links.[N].href
    string    链接地址
  clusterMode
    string    集群模式：sharding(分片集群)
  task.description
    string    任务描述
  task.id
    string    任务id
  task.name
    string    任务名称
  created
    string    集群创建时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ
  statusDetail
    string    集群状态描述：Normal（正常）
  config_status
    string    集群配置状态：
    - In-Sync：配置已同步。
    - Applying：配置中。
    - Sync-Failure：配置失败
  actionProgress.CREATING
    string    创建集群进度，例如：29%
  actionProgress.GROWING
    string    扩容集群进度，例如：29%
  actionProgress.RESTORING
    string    恢复集群进度，例如：29%
  actionProgress.SNAPSHOTTING
    string    集群快照进度，例如：29%
  actionProgress.REPAIRING
    string    修复集群进度，例如：29%
  name
    string    集群名称
  id
    string    集群ID
  isFrozen
    string    集群是否冻结：0：否1：是
  actions.[N]
    array<string>    集群配置状态：In-Sync：配置已同步。Applying：配置中。Sync-Failure：配置失败
  updated
    string    集群更新时间，格式为 ISO8601：YYYY-MM-DDThh:mm:ssZ
  status
    string    集群状态：
    - 100：创建中
    - 200：正常
    - 300：失败
    - 303：创建失败
    - 800：冻结
    - 900：已关机
    - 910：正在关机
    - 920：正在开机
  eps_id
    string    企业项目ID
  tags.[N].value
    string    标签键
  tags.[N].key
    string    标签值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actionProgress": {},
  "actions": "REBOOTING",
  "created": "2018-09-05T08:38:25",
  "id": "bae65496-643e-47ca-84af-948672de7eeb",
  "instances": [
    {
      "actions": "REBOOTING",
      "config_status": "In-Sync",
      "flavor": {
        "id": "fb8fe666-6734-4b11-bc6c-43d11db3c745"
      },
      "id": "635dce67-3df8-4756-b4c7-90e45e687367",
      "isFrozen": "0",
      "name": "cdm-c018",
      "status": "200",
      "type": "cdm",
      "volume": {
        "size": "100",
        "type": "LOCAL_DISK"
      }
    }
  ],
  "isFrozen": "0",
  "name": "cdm-c018",
  "publicEndpoint": "49.xx.xx.10",
  "status": "200",
  "statusDetail": "Normal",
  "updated": "2018-09-05T08:38:25"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
