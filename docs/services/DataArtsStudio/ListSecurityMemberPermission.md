# ListSecurityMemberPermission

查询我的权限、空间账号权限

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/permission-governance/my-permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --account_type
    optional    string    query    权限账号类型
    * SELF_ACCOUNT 个人账号权限
    * WORKSPACE_ACCOUNT 空间调度账号权限
  --database_name
    optional    string    query    数据库名称
  --datasource_type
    optional    string    query    数据源类型,HIVE
  --expire_status
    optional    string    query    权限状态,REVOKE_FAILED,TO_BE_REVOKE,INACTIVE,PERMANENTLY_ACTIVE,ACTIVE,EXPIRE_SOON
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    排序参数,EXPIRE_TIME
  --order_by_asc
    optional    boolean    query    升序/降序。true升序，fasle降序
  --table_name
    optional    string    query    表名称
  --user_name
    optional    string    query    用户名
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityMemberPermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityMemberPermission --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "account_type": "value",
    "database_name": "value",
    "datasource_type": "value",
    "expire_status": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true,
    "table_name": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityMemberPermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    权限总数
  result.[N].cluster_id
    string    集群id
  result.[N].cluster_name
    string    集群名称
  result.[N].column_name
    string    列名
  result.[N].database_name
    string    数据库名
  result.[N].datasource_type
    string    数据源类型,HIVE
  result.[N].expire_msg
    string    到期信息
  result.[N].expire_status
    string    权限状态,REVOKE_FAILED,TO_BE_REVOKE,INACTIVE,PERMANENTLY_ACTIVE,ACTIVE,EXPIRE_SOON
  result.[N].expire_time
    integer    到期时间
  result.[N].id
    string    权限id
  result.[N].instance_id
    string    实例id
  result.[N].member_id
    string    成员id
  result.[N].member_name
    string    成员名称
  result.[N].permission_action
    string    权限类别,ALL,SELECT,UPDATE,CREATE,DROP,ALTER,INDEX,LOCK,READ,WRITE
  result.[N].permission_action_code
    integer    权限位图
  result.[N].project_id
    string    项目ID
  result.[N].row_level_security
    string    行级权限表达式
  result.[N].row_level_security_desc
    string    行级权限描述
  result.[N].renewal_status
    string    续期工单状态，可选值：
    * ORDER_WAITING_APPROVE  工单待审批
    * NO_ORDER  无工单
    * ORDER_REJECT  工单已拒绝
  result.[N].schema_name
    string    schema名称
  result.[N].table_name
    string    表名
  result.[N].workspace_id
    string    工作空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "cluster_id": "ec26b187-626a-4e89-bd1f-6824fbcfb2b6",
      "cluster_name": "mrs_noauth_autotest_do_not_del",
      "column_name": "*",
      "database_name": "dls",
      "datasource_type": "HIVE",
      "expire_msg": "MRS ranger connection does not exist. Please go to the management center to create a MRS ranger connection for the cluster: [mrs_noauth_autotest_do_not_del].",
      "expire_status": "REVOKE_FAILED",
      "expire_time": 1762099200000,
      "id": "00279a40593d411abd2fdfdc1a4d3480",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "member_id": "0833a573fe80d5401f6dc010a775569a",
      "member_name": "ei_dayu_y00321344_01",
      "permission_action": "SELECT",
      "permission_action_code": 2,
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "row_level_security": null,
      "row_level_security_desc": null,
      "schema_name": "",
      "table_name": "aa11111",
      "workspace_id": "4f6186e2483245bf87a3b8a907ad5595"
    }
  ],
  "total": 227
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
