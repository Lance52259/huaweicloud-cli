# ListApplicationPermissions

查询应用实例级/项目级权限矩阵，传递app_id时，查询应用实例级权限矩阵；未传app_id，传递project_id时，查询应用项目级权限矩阵。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v3/applications/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_id
    optional    string    query    应用id
  --project_id
    optional    string    query    项目id
```

## 请求示例

```bash
hcloud CodeArtsDeploy ListApplicationPermissions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].can_modify
    boolean    是否有编辑权限
  result.[N].can_delete
    boolean    是否有删除的权限
  result.[N].can_view
    boolean    是否有查看权限
  result.[N].can_execute
    boolean    是否有执行权限
  result.[N].can_copy
    boolean    是否有复制权限
  result.[N].can_manage
    boolean    是否有管理权限，包含增删改查执行以及权限修改
  result.[N].can_create_env
    boolean    是否有新建环境权限
  result.[N].can_disable
    boolean    是否有禁用权限
  result.[N].name
    string    角色名称
  result.[N].region
    string    局点信息
  result.[N].role_id
    string    角色id
  result.[N].role_type
    string    角色类型， app-creator： 应用创建者； project： 项目管理员；template-customized-inst：系统角色； template-project-customized、project-customized：自定义角色
  status
    string    请求成功失败状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "can_copy": true,
      "can_create_env": true,
      "can_delete": true,
      "can_disable": true,
      "can_execute": true,
      "can_manage": true,
      "can_modify": true,
      "can_view": true,
      "name": "应用创建者",
      "region": "cn-north-7",
      "role_id": "0",
      "role_type": "app-creator"
    },
    {
      "can_copy": true,
      "can_create_env": true,
      "can_delete": true,
      "can_disable": true,
      "can_execute": true,
      "can_manage": true,
      "can_modify": true,
      "can_view": true,
      "name": "项目管理员",
      "region": "cn-north-7",
      "role_id": "2e510051361942a8b7ecea00144172b3",
      "role_type": "project"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
