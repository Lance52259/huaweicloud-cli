# ListSecurityMemberSyncTasks

查询用户同步列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/member-sync-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --cluster_name
    optional    string    query    集群名称
  --cluster_type
    optional    string    query    集群类型
    * MRS数据源
    * DWS数据源
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    排序字段
    * CLUSTER_NAME  按照集群名称排序
    * CREATE_TIME   按照创建时间排序
    * UPDATE_TIME   按照更新时间排序
    * SYNC_TIME     按照同步时间排序
  --order_by_asc
    optional    boolean    query    是否升序（仅指定排序参数时有效）。
  --schedule_status
    optional    string    query    用户同步任务调度状态
    * NOT_SCHEDULE 未启用调度
    * SCHEDULING 调度中
  --sync_status
    optional    string    query    同步状态
    * UNKNOWN 未知
    * NOT_SYNC 未同步
    * SYNCING 同步中
    * SYNC_SUCCESS 同步成功
    * SYNC_FAIL 同步失败
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityMemberSyncTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityMemberSyncTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "cluster_type": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true,
    "schedule_status": "value",
    "sync_status": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityMemberSyncTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    用户同步任务总条数。
  tasks.[N].id
    string    用户同步任务id。
  tasks.[N].project_id
    string    项目ID。
  tasks.[N].domain_id
    string    租户ID。
  tasks.[N].instance_id
    string    实例ID。
  tasks.[N].data_connection_workspace
    string    数据连接工作空间ID。
  tasks.[N].cluster_type
    string    集群类型
    * MRS集群
    * DWS集群
  tasks.[N].data_connection_id
    string    数据连接id。
  tasks.[N].data_connection_name
    string    数据连接名称。
  tasks.[N].cluster_id
    string    集群id。
  tasks.[N].cluster_name
    string    集群名称。
  tasks.[N].schedule_start_hour
    integer    调度开始时间, 单位为小时, 0~23。
  tasks.[N].schedule_end_hour
    integer    调度结束时间, 单位为小时, 0~23。
  tasks.[N].schedule_period
    string    调度周期
    * MINUTE  分钟为单位调度
    * HOUR    小时为单位调度
  tasks.[N].schedule_interval
    integer    调度间隔。
  tasks.[N].schedule_status
    string    调度状态
    * NOT_SCHEDULE  未启用任务调度
    * SCHEDULING    任务调度中
  tasks.[N].sync_status
    string    同步状态
    * UNKNOWN 未知
    * NOT_SYNC 未同步
    * SYNCING 同步中
    * SYNC_SUCCESS 同步成功
    * SYNC_FAIL 同步失败
  tasks.[N].sync_msg
    string    同步日志。
  tasks.[N].sync_time
    integer    同步时间。
  tasks.[N].create_time
    integer    创建时间。
  tasks.[N].create_user
    string    创建者。
  tasks.[N].update_time
    integer    更新时间。
  tasks.[N].update_user
    string    更新者。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "cluster_id": "c94a9133-ef65-47ad-9483-bfa8c5eaa101",
      "cluster_name": "dws_ssl_4autotest_nomodify",
      "cluster_type": "DWS",
      "create_time": 1710856132000,
      "create_user": "ei_dayu_xxxx_01",
      "data_connection_id": "3190d3fa8bad4de19c20572b181eb00c",
      "data_connection_name": "dws_0319",
      "data_connection_workspace": "f7bc8f2a71524d268c4293974e3dc35b",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "id": "088c2b59114405ab4fbc0df5bd05202b",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "schedule_end_hour": 6,
      "schedule_interval": 4,
      "schedule_period": "HOUR",
      "schedule_start_hour": 0,
      "schedule_status": "NOT_SCHEDULE",
      "sync_msg": "[2024-03-20 10:25:54] ===\u003e Submit job to datamanager failed:[{\"duration\":0.0,\"jobId\":\"9324a84d-e151-44ee-aafc-c6a6c2084b0c\",\"jobType\":\"\",\"message\":\"ERROR: role \\\"iam_group_xxxx\\\" cannot be dropped because some objects depend on it\\n  Detail: target of row level security policy dls_xxxx_userANDgroups on table all_data_type_0805_03\\ntarget of row level security policy dls_xxxx_ALLgroups on table all_data_type_0805_03\\ntarget of row level security policy dls_xxxx_asdasdsd on table absx\",\"rowCount\":0,\"rows\":[],\"schema\":[],\"status\":\"FAILED\",\"totalRowCount\":0}]",
      "sync_status": "SYNC_FAIL",
      "sync_time": 1710901516000,
      "update_time": 1710856132000,
      "update_user": "ei_dayu_xxxx_01"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
