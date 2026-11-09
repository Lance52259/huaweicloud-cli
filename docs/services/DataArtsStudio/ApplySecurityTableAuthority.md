# ApplySecurityTableAuthority

提交表权限申请

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/permission-application/table`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --approver.id
    optional    string    body    审批人id
  --approver.name
    optional    string    body    审批人姓名
  --approver.permission_set_id
    optional    string    body    权限集id
  --approver.table_approver_type
    optional    string    body    安全管理员：SECURITY_MANAGER，空间权限集管理员WORKSPACE_PERMISSION_SET_MANAGER，权限集管理员PERMISSION_SET_MANAGER
  --approver.type
    optional    integer    body    审批人类型, 0 用户  1 用户组  2 角色（空间管理员）
  --approver.workspace_id
    optional    string    body    空间id
  --proposers.[N].id
    optional    string    body    申请人id，用户组id
  --proposers.[N].name
    optional    string    body    申请人姓名
  --proposers.[N].type
    optional    integer    body    审批人类型, 0 用户  1 用户组
  --reason
    optional    string    body    申请理由
  --table_info.cluster_id
    optional    string    body    集群id,dli传DLI，dws和mrs-hive传对应的集群id
  --table_info.database_name
    optional    string    body    数据库名称
  --table_info.datasource_type
    optional    string    body    数据源类型,hive,dws,dli
  --table_info.expire_time
    optional    integer    body    权限到期时间时间戳，毫秒。
  --table_info.instance_id
    optional    string    body    实例id
  --table_info.schema_name
    optional    string    body    schema名称，dws需要传这个字段
  --table_info.table_name
    optional    string    body    表名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ApplySecurityTableAuthority --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ApplySecurityTableAuthority --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "approver": {
      "id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
      "name": "Workspace Manager(xu_test)",
      "permission_set_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
      "table_approver_type": "SECURITY_MANAGER",
      "type": 2,
      "workspace_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
    },
    "proposers": [
      {
        "id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
        "name": "nameTest",
        "type": 0
      }
    ],
    "reason": "测试使用",
    "table_info": {
      "cluster_id": "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
      "database_name": "testdb",
      "datasource_type": "hive",
      "expire_time": 1730012519194,
      "instance_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
      "schema_name": "dbs",
      "table_name": "testtable"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ApplySecurityTableAuthority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  describe
    string    描述
  permission_center_url
    string    审批页面地址
  workspace_id
    string    工作空间id
  application_id
    string    工单id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
  "describe": "数据安全-权限审批",
  "permission_center_url": "/dls/#/permissionList/permissionCenter",
  "workspace_id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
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
