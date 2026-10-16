# ListEnvironmentPermissions

查询环境权限。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/applications/{{application_id}}/environments/{{environment_id}}/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    path    应用id
  --environment_id
    required    string    path    环境id
```

## 请求示例

```bash
hcloud CodeArtsDeploy ListEnvironmentPermissions --cli-profile=profileName --application_id=value --environment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    权限id
  [N].role_id
    string    角色id
  [N].devuc_role_id_list.[N]
    array<string>    角色id列表
  [N].role_type
    string    角色类型， environment-creator： 环境创建者； project： 项目管理员；template-customized-inst：系统角色； template-project-customized、project-customized：自定义角色
  [N].name
    string    角色名称
  [N].region
    string    局点信息
  [N].environment_id
    string    环境id
  [N].can_view
    boolean    是否有查看权限
  [N].can_edit
    boolean    是否有编辑权限
  [N].can_delete
    boolean    是否有删除权限
  [N].can_deploy
    boolean    是否有部署权限
  [N].can_manage
    boolean    是否有权限管理权限
  [N].create_time
    string    创建时间
  [N].update_time
    string    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "can_delete": true,
    "can_deploy": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true,
    "create_time": "2024-06-21 17:23:55.0",
    "devuc_role_id_list": null,
    "environment_id": "be3e9690d6f64b23b54e79cd02c4b156",
    "id": 99213234,
    "name": "环境创建者",
    "region": "region",
    "role_id": "0",
    "role_type": "environment-creator",
    "update_time": "2024-06-21 17:23:55.0"
  },
  {
    "can_delete": true,
    "can_deploy": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true,
    "create_time": "2024-06-21 17:23:55.0",
    "devuc_role_id_list": null,
    "environment_id": "be3e9690d6f64b23b54e79cd02c4b156",
    "id": 99213235,
    "name": "项目管理员",
    "region": "region",
    "role_id": "a2e65d2647574f8491cac659a0249d24",
    "role_type": "project",
    "update_time": "2024-06-21 17:23:55.0"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
