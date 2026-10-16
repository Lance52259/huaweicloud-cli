# ListAuthProperties

获取资源属性值

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/authorization/cooperate-authorization/properties`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --resource_id
    optional    string    query    资源ID。
  --resource_type
    optional    string    query    资源类型。
    支持的资源类型：datasource, dataset, dashboard, screen。
```

## 请求示例

```bash
hcloud DataArtsInsight ListAuthProperties --cli-profile=profileName --project_id=value --X-Workspace-Id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auth_switch_config.{*}
    boolean    权限点开关。取值为true或者false，用于区分对应开关是否打开。
    •	edit：编辑权限
    •	export：导出权限
    •	read：查看权限
    •	use：使用权限
    说明
    •	权限之间有依赖关系， 授予edit权限，自动关联授予read和export或者use权限；授予了export权限，自动关联授予read权限。
    •	对仪表板和大屏来说， 权限点有三个， edit, export, read，
    例如{"edit": false, "read": true, "export": true}， 表示打开了查看和导出的权限。
    •	对于数据源、数据集、领域来说，权限点有两个，edit，use， 对应编辑和使用权限。
    例如{"use": true, "edit": false} ，表示仅打开使用权限。
  create_date
    integer    资源创建时间。
  create_user
    string    资源创建用户ID。
  create_user_name
    string    资源创建人名称。
  id
    string    资源协同授权属性记录表ID。
  owner
    string    资源所有者ID。
  project_id
    string    项目ID。
  resource_id
    string    资源ID。
  resource_type
    string    资源类型：
    •	datasource：数据源
    •	dataset：数据集
    •	dashboard：仪表板
    •	screen：大屏
  update_date
    integer    修改时间。
  update_user
    string    修改人ID。
  update_user_name
    string    修改人姓名。
  workspace_id
    string    工作空间ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_switch_config": {
    "edit": false,
    "read": true
  },
  "create_date": 1682576908274,
  "create_user": "aoeusth",
  "create_user_name": "test_user",
  "id": "xxxxx1f0-dea2-472c-aa9c-25928f74xxxx",
  "owner": "xxxxx4a863a94b0ba2887b80dcxxxx3",
  "project_id": "9c3043axxxac4055888643b331a0bxxx",
  "resource_id": "xxxx406b-8662-4adb-a028-a55cxxxx1166",
  "resource_type": "dataset",
  "update_date": 1683343425273,
  "update_user": "aeousth",
  "update_user_name": "test_user",
  "workspace_id": "66a2c96809ad4f62ba09e6b6eeaa2146"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
