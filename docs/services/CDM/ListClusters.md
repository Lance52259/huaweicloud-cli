# ListClusters

查询集群列表接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CDM ListClusters --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clusters.[N].customerConfig.failureRemind
    string    失败提醒。
  clusters.[N].customerConfig.clusterName
    string    集群类型。
  clusters.[N].customerConfig.serviceProvider
    string    服务提供
  clusters.[N].customerConfig.localDisk
    string    是否本地磁盘。
  clusters.[N].customerConfig.ssl
    string    是否使用ssl。
  clusters.[N].customerConfig.createFrom
    string    创建来源
  clusters.[N].customerConfig.resourceId
    string    资源ID
  clusters.[N].customerConfig.flavorType
    string    规格类型
  clusters.[N].customerConfig.workSpaceId
    string    工作空间ID
  clusters.[N].customerConfig.trial
    string    适用
  clusters.[N].datastore.type
    string    类型，一般为cdm。
  clusters.[N].datastore.version
    string    集群版本。
  clusters.[N].instances.[N].flavor.id
    string    节点虚拟机的规格ID。
  clusters.[N].instances.[N].flavor.links.[N].rel
    string    关系
  clusters.[N].instances.[N].flavor.links.[N].href
    string    链接地址
  clusters.[N].instances.[N].volume.type
    string    节点的磁盘类型，只支持本地磁盘
  clusters.[N].instances.[N].volume.size
    integer    节点磁盘大小，单位G。
  clusters.[N].instances.[N].status
    string    节点状态：
    - 100：创建中。
    - 200：正常。
    - 300：失败。
    - 303：创建失败。
    - 400：已删除。
    - 800：冻结。
  clusters.[N].instances.[N].actions.[N]
    array<string>    节点操作状态列表：
    - REBOOTING：重启中。
    - RESTORING：恢复中。
    - REBOOT_FAILURE：重启失败。
  clusters.[N].instances.[N].type
    string    节点类型，只支持一种类型“cdm”。
  clusters.[N].instances.[N].id
    string    节点的虚拟机ID。
  clusters.[N].instances.[N].name
    string    节点的虚拟机名称。
  clusters.[N].instances.[N].isFrozen
    string    节点是否冻结：0：否。1：是。
  clusters.[N].instances.[N].components
    string    组件
  clusters.[N].instances.[N].config_status
    string    节点配置状态（查询集群列表时为null）：
    - In-Sync：配置已同步。
    - Applying：配置中。
    - Sync-Failure：配置失败。
  clusters.[N].instances.[N].role
    string    实例角色
  clusters.[N].instances.[N].group
    string    分组
  clusters.[N].instances.[N].links.[N].rel
    string    关系
  clusters.[N].instances.[N].links.[N].href
    string    链接地址
  clusters.[N].instances.[N].paramsGroupId
    string    组件分组id
  clusters.[N].instances.[N].publicIp
    string    公网ip
  clusters.[N].instances.[N].manageIp
    string    管理ip
  clusters.[N].instances.[N].trafficIp
    string    流量ip
  clusters.[N].instances.[N].shard_id
    string    分片id
  clusters.[N].instances.[N].manage_fix_ip
    string    管理修复ip
  clusters.[N].instances.[N].private_ip
    string    私有ip
  clusters.[N].instances.[N].internal_ip
    string    内部ip
  clusters.[N].instances.[N].resource.[N].resource_id
    string    资源id
  clusters.[N].instances.[N].resource.[N].resource_type
    string    资源类型：server(服务器)
  clusters.[N].azName
    string    az名称
  clusters.[N].dbuser
    string    数据库用户
  clusters.[N].flavorName
    string    规格名称
  clusters.[N].recentEvent
    integer    事件数
  clusters.[N].isAutoOff
    boolean    自动关机
  clusters.[N].isScheduleBootOff
    boolean    选择是否启用定时开关机功能。定时开关机功能和自动关机功能不可同时开启
  clusters.[N].clusterMode
    string    集群模式：sharding(分片集群)
  clusters.[N].namespace
    string    命名空间
  clusters.[N].task.description
    string    任务描述
  clusters.[N].task.id
    string    任务id
  clusters.[N].task.name
    string    任务名称
  clusters.[N].publicEndpoint
    string    集群绑定的EIP
  clusters.[N].actionProgress.CREATING
    string    创建集群进度，例如：29%
  clusters.[N].actionProgress.GROWING
    string    扩容集群进度，例如：29%
  clusters.[N].actionProgress.RESTORING
    string    恢复集群进度，例如：29%
  clusters.[N].actionProgress.SNAPSHOTTING
    string    集群快照进度，例如：29%
  clusters.[N].actionProgress.REPAIRING
    string    修复集群进度，例如：29%
  clusters.[N].created
    string    集群创建时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ
  clusters.[N].bakExpectedStartTime
    string    开始时间
  clusters.[N].bakKeepDay
    integer    保留时间
  clusters.[N].name
    string    集群名称
  clusters.[N].statusDetail
    string    集群状态描述：Normal（正常）
  clusters.[N].id
    string    集群ID
  clusters.[N].isFrozen
    string    集群是否冻结：0：否 1：是
  clusters.[N].updated
    string    集群更新时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ
  clusters.[N].status
    string    集群状态：
    - 100：创建中
    - 200：正常
    - 300：失败
    - 303：创建失败
    - 500：重启中
    - 800：冻结
    - 900：已关机
    - 910：正在关机
    - 920：正在开机
  clusters.[N].failedReasons.CREATE_FAILED.errorCode
    string    错误码
  clusters.[N].failedReasons.CREATE_FAILED.errorMsg
    string    失败原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clusters": [
    {
      "actionProgress": {},
      "config_status": "In-Sync",
      "created": "2018-09-05T08:38:25",
      "id": "bae65496-643e-47ca-84af-948672de7eeb",
      "isFrozen": "0",
      "name": "cdm-c018",
      "publicEndpoint": "49.xx.xx.10",
      "status": "200",
      "statusDetail": "Normal",
      "updated": "2018-09-05T08:38:25"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
