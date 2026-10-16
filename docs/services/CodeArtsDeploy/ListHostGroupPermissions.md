# ListHostGroupPermissions

根据主机集群id查询主机集群权限矩阵。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/host-groups/{{group_id}}/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    主机集群id
```

## 请求示例

```bash
hcloud CodeArtsDeploy ListHostGroupPermissions --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].region
    string    局点信息
  [N].role_id
    string    角色id
  [N].devuc_role_id_list.[N]
    array<string>    角色id列表
  [N].name
    string    角色名称
  [N].group_id
    string    主机集群id
  [N].can_view
    boolean    是否有查看权限
  [N].can_edit
    boolean    是否有编辑权限
  [N].can_delete
    boolean    是否有删除权限
  [N].can_add_host
    boolean    是否有添加主机权限
  [N].can_manage
    boolean    是否有权限管理权限
  [N].can_copy
    boolean    是否有拷贝权限
  [N].create_time
    string    创建时间
  [N].update_time
    string    修改时间
  [N].role_type
    string    角色类型，project-customized：自定义角色；template-project-customized：系统自定义角色； template-customized-inst：系统角色；cluster-creator：集群创建者；project_admin：项目创建者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "can_add_host": true,
    "can_copy": true,
    "can_delete": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true,
    "create_time": "2024-05-31 14:32:59.0",
    "devuc_role_id_list": null,
    "group_id": "2a8c2da888c04a5eaff10d0787c90ea4",
    "name": "主机集群创建者",
    "region": "region",
    "role_id": "0",
    "role_type": "cluster-creator",
    "update_time": "2024-05-31 14:32:59.0"
  },
  {
    "can_add_host": true,
    "can_copy": true,
    "can_delete": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true,
    "create_time": "2024-05-31 14:32:59.0",
    "devuc_role_id_list": null,
    "group_id": "2a8c2da888c04a5eaff10d0787c90ea4",
    "name": "项目管理员",
    "region": "region",
    "role_id": "a2e65d2647574f8491cac659a0249d24",
    "role_type": "project",
    "update_time": "2024-05-31 14:32:59.0"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
