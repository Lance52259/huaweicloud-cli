# SaveOrUpdateAuthProperties

保存或修改资源属性值。

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/authorization/cooperate-authorization/properties`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --auth_switch_config.{*}
    optional    boolean    body    权限点开关。取值为true或者false，用于区分对应开关是否打开。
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
  --resource_id
    optional    string    body    资源ID。
  --resource_type
    optional    string    body    资源类型，目前有datasource, dataset, dashboard, screen
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsInsight SaveOrUpdateAuthProperties --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight SaveOrUpdateAuthProperties --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_switch_config": {
      "{*}": true
    },
    "resource_id": "d0d7919c-4e87-462e-bb32-da82bf8be44e",
    "resource_type": "dashboard"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsInsight SaveOrUpdateAuthProperties --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  "auth_switch_config": "{read: true, edit: true, export: true}",
  "create_date": 1688022840899,
  "create_user": "de9cb4a863a94b0ba2887b80dc18d273",
  "create_user_name": "ei_dlv_***_01",
  "id": "78215911-edbd-478b-bd6b-9cb7f0407598",
  "owner": "de9cb4a863a94b0ba2887b80dc18d273",
  "project_id": "9c3043ab4dac4055888643b331a0b227",
  "resource_id": "d0d7919c-4e87-462e-bb32-da82bf8be44e",
  "resource_type": "dashboard",
  "update_date": 1688023886860,
  "update_user": "de9cb4a863a94b0ba2887b80dc18d273",
  "update_user_name": "ei_dlv_***_01",
  "workspace_id": "66a2c96809ad4f62ba09e6b6eeaa2146"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
