# UpdateSecurityResourcePermissionPolicy

更新空间资源权限策略

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/security/permission-resource/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --policy_id
    required    string    path    空间资源权限策略id。
  --members.[N].member_id
    required    string    body    成员id
  --members.[N].member_name
    required    string    body    成员名称
  --policy_name
    required    string    body    策略名称：英文和汉字开头, 支持英文、汉字、数字、下划线, 2-64字符
  --resources.[N].resource_id
    required    string    body    资源id
  --resources.[N].resource_name
    required    string    body    资源名称
  --resources.[N].resource_type
    required    string    body    资源类型:DATA_CONNECTION,AGENCY
  --members.[N].member_type
    optional    string    body    成员类型:USER,USER_GROUP,WORKSPACE_ROLE，分别代表空间用户、空间用户组、空间角色
```

## 请求示例

1. 执行 `hcloud DataArtsStudio UpdateSecurityResourcePermissionPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateSecurityResourcePermissionPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "members": [
      {
        "member_id": "value",
        "member_name": "value",
        "member_type": "value"
      }
    ],
    "policy_name": "value",
    "resources": [
      {
        "resource_id": "value",
        "resource_name": "value",
        "resource_type": "value"
      }
    ]
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateSecurityResourcePermissionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_id
    string    策略id
  policy_name
    string    策略名称
  resources.[N].resource_id
    string    资源id
  resources.[N].resource_name
    string    资源名称
  resources.[N].resource_type
    string    资源类型:DATA_CONNECTION,AGENCY
  members.[N].member_id
    string    成员id
  members.[N].member_name
    string    成员名称
  members.[N].member_type
    string    成员类型:USER,USER_GROUP,WORKSPACE_ROLE，分别代表空间用户、空间用户组、空间角色
  create_time
    integer    创建时间
  create_user
    string    创建用户
  update_time
    integer    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1698202688247,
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
  "policy_id": "b43927a45a514e93ba70524b28923500",
  "policy_name": "test_dataconnection_permission_policy",
  "resources": [
    {
      "resource_id": "7c8a2d85d917492bb3195377cd9c36be",
      "resource_name": "hive",
      "resource_type": "DATA_CONNECTION"
    }
  ],
  "update_time": 1698202688247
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
