# ListSecurityResourcePermissions

查询空间资源权限策略列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/permission-resource`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --limit
    optional    integer    query    limit
  --member_name
    optional    string    query    成员名称
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    排序参数, NAME,UPDATE_TIME。
  --order_by_asc
    optional    boolean    query    是否升序（仅指定排序参数时有效）
  --policy_name
    optional    string    query    策略名称。
  --resource_name
    optional    string    query    授权资源名称。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityResourcePermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityResourcePermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "member_name": "value",
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true,
    "policy_name": "value",
    "resource_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityResourcePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    空间资源权限策略总条数
  policies.[N].policy_id
    string    策略id
  policies.[N].policy_name
    string    策略名称
  policies.[N].resources.[N].resource_id
    string    资源id
  policies.[N].resources.[N].resource_name
    string    资源名称
  policies.[N].resources.[N].resource_type
    string    资源类型:DATA_CONNECTION,AGENCY
  policies.[N].members.[N].member_id
    string    成员id
  policies.[N].members.[N].member_name
    string    成员名称
  policies.[N].members.[N].member_type
    string    成员类型:USER,USER_GROUP,WORKSPACE_ROLE，分别代表空间用户、空间用户组、空间角色
  policies.[N].create_time
    integer    创建时间
  policies.[N].create_user
    string    创建用户
  policies.[N].update_time
    integer    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policies": [
    {
      "create_time": 1698202688000,
      "create_user": "ei_dayu_test_01",
      "members": [
        {
          "member_id": "fea96c90024711b8bf8d6886407b814b",
          "member_name": "common_user",
          "member_type": "USER"
        },
        {
          "member_id": "0833a5736980d53b0f22c0102ffcbfc0",
          "member_name": "ei_dayu_test_usergroup_01",
          "member_type": "USER_GROUP"
        }
      ],
      "policy_id": "fea96c90024711b8bf8d6886407b814b",
      "policy_name": "test_permission_resource",
      "resources": [
        {
          "resource_id": "7c8a2d85d917492bb3195377cd9c36be",
          "resource_name": "hive",
          "resource_type": "DATA_CONNECTION"
        }
      ],
      "update_time": 1698202688000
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
