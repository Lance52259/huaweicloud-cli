# ListSecurityTableApprovers

获取表权限审批人列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/permission-application/table/approvers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    optional    string    body    集群id,dli传DLI，dws和mrs-hive传对应的集群id
  --database_name
    optional    string    body    数据库名称
  --datasource_type
    optional    string    body    数据源类型,hive,dws,dli
  --expire_time
    optional    integer    body    权限到期时间时间戳，毫秒。
  --instance_id
    optional    string    body    实例id
  --schema_name
    optional    string    body    schema名称，dws需要传这个字段
  --table_name
    optional    string    body    表名称
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityTableApprovers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityTableApprovers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": "value",
    "database_name": "value",
    "datasource_type": "value",
    "expire_time": 1,
    "instance_id": "value",
    "schema_name": "value",
    "table_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityTableApprovers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  approvers.[N].id
    string    审批人id
  approvers.[N].name
    string    审批人姓名
  approvers.[N].permission_set_id
    string    权限集id
  approvers.[N].type
    integer    审批人类型, 0 用户  1 用户组  2 角色（空间管理员）
  approvers.[N].workspace_id
    string    空间id
  approvers.[N].table_approver_type
    string    安全管理员：SECURITY_MANAGER，空间权限集管理员WORKSPACE_PERMISSION_SET_MANAGER，权限集管理员PERMISSION_SET_MANAGER
  has_table_rule
    boolean    是否已经有权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approvers": [
    {
      "id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
      "name": "Workspace Manager(xu_test)",
      "permission_set_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
      "table_approver_type": "SECURITY_MANAGER",
      "type": 2,
      "workspace_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
    }
  ],
  "has_table_rule": false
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
