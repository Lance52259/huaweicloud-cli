# ListSecurityApprovals

获取工单列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/openapi/permission-approve/approvals`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --application_end_time
    optional    integer    query    申请结束时间
  --application_start_time
    optional    integer    query    申请开始时间
  --approval_id
    optional    string    query    工单id
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    排序参数, START_TIME,END_TIME
  --order_by_desc
    optional    boolean    query    升降序
  --proposer_name
    optional    string    query    申请人名称
  --status_list
    optional    array<integer>    query    工单状态
  --workspace_id
    optional    string    query    工作空间id
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityApprovals --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityApprovals --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "application_end_time": 1,
    "application_start_time": 1,
    "approval_id": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "order_by_desc": true,
    "proposer_name": "value",
    "status_list": [
      "value1"
    ],
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityApprovals --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  approvals.[N].approval_dispatch_error_msg
    string    审批外发失败消息
  approvals.[N].approval_dispatch_status
    string    审批外发状态，0表示成功，1表示失败，null表示非SMN节点
  approvals.[N].approval_type
    string    申请类型, DATA_PERMISSION
  approvals.[N].approve_reason
    string    申请原因
  approvals.[N].current_node_id
    string    当前审批节点id
  approvals.[N].current_node_name
    string    当前审批节点审批人
  approvals.[N].current_node_type
    string    当前审批节点审批人类型
  approvals.[N].detail.cluster_id
    string    集群id
  approvals.[N].detail.cluster_name
    string    集群名称
  approvals.[N].detail.datasource_type
    string    数据源类型
    - HIVE数据源
    - DWS数据源
    - [DLI数据源](tag:nohcs)
  approvals.[N].detail.expire_time
    integer    超时时间
  approvals.[N].detail.permissions.[N].column_name
    string    列名称
  approvals.[N].detail.permissions.[N].database_name
    string    库名称
  approvals.[N].detail.permissions.[N].permission_action.[N]
    array<string>    权限操作,SELECT,
  approvals.[N].detail.permissions.[N].permission_set_id
    string    申请权限所在的空间权限集
  approvals.[N].detail.permissions.[N].schema_name
    string    schema名称
  approvals.[N].detail.permissions.[N].secrecy_level_id
    string    密级
  approvals.[N].detail.permissions.[N].table_name
    string    表名
  approvals.[N].detail.proposers.[N].id
    string    申请人id
  approvals.[N].detail.proposers.[N].name
    string    申请人名称
  approvals.[N].detail.proposers.[N].type
    string    申请人类型,USER,USER_GROUP,ROLE,WORKSPACE_ACCOUNT
  approvals.[N].end_time
    integer    工单结束时间
  approvals.[N].expire_time
    integer    到期时间
  approvals.[N].id
    string    工单id
  approvals.[N].instance_id
    string    实例id
  approvals.[N].permission_set_id
    string    审批人所在权限集id
  approvals.[N].project_id
    string    项目id
  approvals.[N].proposer_id
    string    申请人id
  approvals.[N].proposer_name
    string    申请人名称
  approvals.[N].proposer_workspace_id
    string    用户申请权限时所在工作空间id
  approvals.[N].reason
    string    拒绝理由
  approvals.[N].start_time
    integer    工单开始时间
  approvals.[N].status
    string    工单状态, WAITING_APPROVE,APPROVED,REJECT,REVOKE
  approvals.[N].workspace_id
    string    工作空间id
  approvals.[N].workspace_name
    string    工作空间名称
  total
    integer    规则组总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approvals": [
    {
      "approval_dispatch_error_msg": null,
      "approval_dispatch_status": null,
      "approval_type": "DATA_PERMISSION",
      "approve_reason": "bb",
      "current_node_id": "workspace_manager_bbf34cc25ba740b2a44c5e45bc31457e",
      "current_node_name": "空间管理员",
      "current_node_type": "WORKSPACE_MANAGER",
      "detail": "string",
      "end_time": "null",
      "expire_time": "null",
      "id": "b14fe287108f4fec94cf27286466261c",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "permission_set_id": "e55b545a336b7ce6f660bb4ade8be108",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "proposer_id": "0833a573fe80d5401f6dc010a775569a",
      "proposer_name": "ei_dayu_y00321344_01",
      "proposer_workspace_id": "null",
      "reason": "null",
      "start_time": 1727253751000,
      "status": "WORKSPACE_MANAGER",
      "workspace_id": "bbf34cc25ba740b2a44c5e45bc31457e",
      "workspace_name": "xu_test"
    }
  ],
  "total": 0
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
