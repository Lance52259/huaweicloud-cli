# ListSubJobs

该接口用于查询异步子任务执行情况,sub_job_ids非空时offset和limit不会生效。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-server-sub-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_type
    required    string    query    job类型
    * `CREATE_SERVER` - 创建服务器
    * `DELETE_SERVER` - 删除服务器
    * `REJOIN_DOMAIN` - 服务器重新加域
    * `CHANGE_SERVER_IMAGE` - 修改服务器镜像
    * `REINSTALL_OS` - 服务器重装操作系统
    * `MIGRATE_SERVER` - 迁移服务器
    * `UPDATE_SERVER_TSVI` - 更新虚拟IP配置
    * `UPGRADE_ACCESS_AGENT` - hda升级
    * `SCHEDULED_TASK` - 定时任务
    * `UPDATE_FREEZE_STATUS` - 更新服务器冻结状态
  --job_id
    optional    string    query    任务ID。
  --limit
    optional    integer    query    查询的数量，值区间[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --status
    optional    string    query    job详情的状态：
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 成功
    * `FAILED` - 失败
    * `ABNORMAL` - 异常
    * `ROLLBACK` - 回滚中
    * `ABORTING` - 取消
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListSubJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListSubJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListSubJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    子任务ID。
  items.[N].job_type
    string    job类型：
    * `CREATE_SERVER` - 创建服务器
    * `DELETE_SERVER` - 删除服务器
    * `UPDATE_FREEZE_STATUS` - 修改服务器冻结状态
    * `CREATE_SERVER_IMAGE` - 构建镜像
    * `REINSTALL_OS` - 重装操作系统
    * `CHANGE_SERVER_IMAGE` - 更换镜像
    * `REJOIN_DOMAIN` - 重新加域
    * `MIGRATE_SERVER` - 迁移服务器
    * `UPGRADE_ACCESS_AGENT` - hda升级
    * `UPDATE_SERVER_TSVI` - 更新虚拟会话IP
    * `SCHEDULED_TASK` - 定时任务job
    * `COLLECT_HDA_LOG` - 收集hda日志
    * `COLLECT_APS_LOG` - 收集aps日志
    * `CREATE_SERVER_SNAPSHOT` - 创建服务器快照
    * `DELETE_SERVER_SNAPSHOT` - 删除服务器快照
    * `RESTORE_SERVER_SNAPSHOT` - 恢复服务器快照
    * `BATCH_INSTALL_APP` - 批量安装应用
    * `INSTALL_CES_AGENT` - 安装CES服务AGENT
    * `UNINSTALL_CES_AGENT` - 卸载CES服务AGENT
  items.[N].job_resource_info.resource_id
    string    客户在云服务Console上可见的资源实例Id，全局唯一，且不可更改，最大64个字符。
     注：“规格变更”场景下（包括升降配），是对某个资源实例的规格进行调整，
     该资源实例其他信息（比如资源Id、资源名称）和运行的业务数据不变化。
  items.[N].job_resource_info.resource_name
    string    资源名称；创建、有最新资源名称场景，必填。
  items.[N].job_resource_info.cloud_service_type
    string    云服务类型编码；新购、规格变更场景，必填：
    - hws.service.type.vdi
    - hws.service.type.marketplace
  items.[N].job_resource_info.resource_type
    string    资源类型编码；新购、规格变更场景，必填:
    -hws.resource.type.workspace.volume： 云办公桌面磁盘
    -hws.resource.type.workspace.desktop： 云办公桌面
    -hws.resource.type.workspace.appstream： 云应用
    -hws.resource.type.workspace.appstreamsession： 云应用多会话
  items.[N].job_resource_info.resource_spec_code
    string    资源规格编码；新购、规格变更场景，必填。
  items.[N].job_resource_info.spec_type.{*}
    object    规格类型，运营上需要呈现和使用的一些规格属性，多个使用K:V格式。
    比如带宽的共享/独享(shareable:true/false)，数据盘的系统盘/数据盘类型(root:true/false)。
    当前针对共享带宽、共享盘使用，必填。
  items.[N].job_resource_info.spec_size
    number    某些规格属性大小：比如带宽大小、数据盘大小。
  items.[N].job_resource_info.measure
    integer    specSize的单位编码，比如GB、M，有specSize时，此字段必填。
  items.[N].job_resource_info.processed_time
    string    处理时间。
  items.[N].job_resource_info.is_main_resource
    integer    该resourceId是否是主资源（仅开通场景使用，其他场景为空）。
    * `1` - 是
    * `0` - 否
  items.[N].job_resource_info.main_resources.[N].relative_resource_id
    string    关联的资源ID。
  items.[N].job_resource_info.main_resources.[N].relative_resource_name
    string    有资源名称的云资源，都需要返回resourceName，如果为空值，则返回“”。
  items.[N].job_resource_info.main_resources.[N].relative_type
    integer    * 关联关系类型，描述relativeResourceId和resourceId间的关联关系：
       * 0：挂载(弱关联)，表示relativeResourceId和resourceId两者有关联关系，
        * 但是两者可以独立使用、分别进行交易，且分别使用和交易都不影响整套云服务的使用；比如云主机和数据盘。 *
        1：绑定(强关联)，表示relativeResourceId和resourceId是强绑定关系，
         两者必须一起使用、一起进行交易，缺少其中一个会造成整套云服务不能使用；比如云主机和系统盘。
              缺省值为0(挂载)。
              subResources中的RelativeResource，此字段是必填；mainResources中的RelativeResource。
  items.[N].job_resource_info.main_resources.[N].relative_cloud_service_type
    string    依赖云服务类型：
    - hws.service.type.ec2
  items.[N].job_resource_info.main_resources.[N].relative_resource_type
    string    依赖资源类型：
    - hws.resource.type.vm
  items.[N].job_resource_info.main_resources.[N].extend_params
    string    扩展信息，Key:Value格式。
  items.[N].job_resource_info.extend_params
    string    expireTime：到期时间，域名注册服务使用。
     UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ（2016-06-28T00:00:00Z）。
  items.[N].job_resource_info.old_resource_id
    string    仅针对ECS/BMS云服务的“切换操作系统”场景使用。
    云主机切换操作系统的资源id会变化场景。
    填写变更前老的资源Id。资源Id未变化，无此字段。
  items.[N].job_resource_info.old_cloud_service_type
    string    仅针对ECS/BMS云服务的“切换操作系统”场景使用：云主机切换操作系统的云服务类型编码会变化场景。
    填写变更前老的云服务类型编码。云服务类型未变化，无此字段。
  items.[N].job_resource_info.old_resource_type
    string    仅针对ECS/BMS云服务“切换操作系统”场景使用。
    云主机切换操作系统的资源类型编码会变化场景。
    填写变更前老的资源类型编码。资源类型未变化，无此字段。
  items.[N].begin_time
    string    任务创建时间。
  items.[N].end_time
    string    任务结束时间。
  items.[N].status
    string    job详情的状态
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 成功
    * `FAILED` - 失败
    * `ABNORMAL` - 异常
    * `ROLLBACK` - 回滚中
    * `ABORTING` - 终止中
  items.[N].error_code
    string    任务执行失败时的错误码。
  items.[N].error_message
    string    任务失败原因。
  items.[N].project_id
    string    项目ID。
  items.[N].job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "begin_time": "2022-03-07T10:40:43.858Z",
      "end_time": "2022-03-07T10:40:43.858Z",
      "error_code": "WKS.00129901",
      "error_message": "The service is now unavailable to process the request.",
      "id": "1",
      "job_id": "1",
      "job_resource_info": {
        "resource_id": "a1a1245-xxxx123d-1425af14",
        "resource_name": "APS-20220902093902-AYOASWQDEJ"
      },
      "job_type": "CREATE_SERVER",
      "project_id": "325f2346-xxxx123d-1425af14",
      "status": "WAITING"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
