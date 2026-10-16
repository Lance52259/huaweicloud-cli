# UpdateHostGroupPermissions

根据主机集群id修改主机集群权限矩阵。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v2/host-groups/{{group_id}}/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    主机集群id
  --permission_name
    required    string    body    权限名称，can_view：查看权限；can_edit：编辑权限；can_delete：删除权限；can_add_host：添加主机权限；can_manage：权限管理权限；can_copy：复制主机权限
  --permission_value
    required    boolean    body    true 有权限，false 无权限
  --project_id
    required    string    body    项目id
  --role_id
    required    string    body    角色id
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy UpdateHostGroupPermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy UpdateHostGroupPermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "permission_name": "value",
    "permission_value": true,
    "project_id": "value",
    "role_id": "value"
  },
  "path": {
    "group_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy UpdateHostGroupPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  region
    string    局点信息
  role_id
    string    角色id
  devuc_role_id_list.[N]
    array<string>    角色id列表
  name
    string    角色名称
  group_id
    string    主机集群id
  can_view
    boolean    是否有查看权限
  can_edit
    boolean    是否有编辑权限
  can_delete
    boolean    是否有删除权限
  can_add_host
    boolean    是否有添加主机权限
  can_manage
    boolean    是否有权限管理权限
  can_copy
    boolean    是否有拷贝权限
  create_time
    string    创建时间
  update_time
    string    修改时间
  role_type
    string    角色类型，project-customized：自定义角色；template-project-customized：系统自定义角色； template-customized-inst：系统角色；cluster-creator：集群创建者；project_admin：项目创建者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_add_host": true,
  "can_copy": true,
  "can_delete": true,
  "can_edit": true,
  "can_manage": true,
  "can_view": true,
  "create_time": null,
  "devuc_role_id_list": null,
  "group_id": "2a8c2da888c04a5eaff10d0787c90ea4",
  "name": null,
  "region": "region",
  "role_id": "0",
  "role_type": "cluster-creator",
  "update_time": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
