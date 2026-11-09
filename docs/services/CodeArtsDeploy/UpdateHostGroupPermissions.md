# UpdateHostGroupPermissions

根据主机集群id修改主机集群权限矩阵。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v2/host-groups/{{group_id}}/permissions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy UpdateHostGroupPermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy UpdateHostGroupPermissions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "permission_name": "can_view",
    "permission_value": false,
    "project_id": "9dfd52fcde9940948318f4cf3eba7e33",
    "role_id": "ca50eb2c62ac4290bd71a52e9b6fddae"
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy UpdateHostGroupPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
