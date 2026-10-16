# ListServerGroups

查询服务器组列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-server-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_type
    optional    string    query    应用组类型：
    * `SESSION_DESKTOP_APP` - 会话桌面app
    * `COMMON_APP` - 普通app
  --enterprise_project_id
    optional    string    query    企业项目ID(字段为空或者0表示使用默认default企业项目)。
  --is_secondary_server_group
    optional    string    query    是否为备服务器组，不传默认查所有：
    true : 是备服务器组。
    false: 主服务器组，默认。
  --limit
    optional    integer    query    查询的数量，值区间[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --server_group_id
    optional    string    query    服务器组唯一标识。
  --server_group_name
    optional    string    query    服务器组名称。
  --tags
    optional    string    query    查询tag字段中包含该值的服务器组。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListServerGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListServerGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_type": "value",
    "enterprise_project_id": "value",
    "is_secondary_server_group": "value",
    "limit": 1,
    "offset": 1,
    "server_group_id": "value",
    "server_group_name": "value",
    "tags": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListServerGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N]
    array<string>    分页查询分组信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "items": [
    {
      "app_group_count": 0,
      "app_server_count": 0,
      "app_server_flavor_count": 0,
      "app_type": "COMMON_APP",
      "create_time": "2023-06-06T14:14:36.416Z",
      "description": "",
      "id": "bc05da52-89df-45ba-8146-13fe3ce7c45a",
      "image_id": "6579b42e-f345-4452-ae3a-fa0687564943",
      "image_name": "ApiExplore_Image_01",
      "is_vdi": false,
      "name": "ApiExpirezSr5_1HgOfh56",
      "os_type": "Windows",
      "ou_name": "",
      "product_id": "workspace.appstream.general.xlarge.2",
      "product_info": {
        "architecture": "x86",
        "charge_mode": "0",
        "cloud_service_type": "hws.service.type.vdi",
        "cond_operation_az": "cn-north-7c(abandon),cn-north-7b(abandon),cn-north-7a(normal)",
        "contain_data_disk": false,
        "cpu": "2",
        "descriptions": "s2.large.2 云应用通用型|2核|4GB内存",
        "domain_ids": [],
        "flavor_id": "s2.large.2",
        "is_gpu": false,
        "memory": "4096",
        "product_id": "workspace.appstream.general.xlarge.2",
        "resource_type": "hws.resource.type.workspace.appstream",
        "sessions": 1,
        "status": "abandon",
        "system_disk_size": "80",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "subnet_id": "a5842cb4-5718-4b0a-8b27-3a3e9c74f977",
      "subnet_name": "subnet-config",
      "system_disk_size": 60,
      "system_disk_type": "SATA",
      "update_time": "2023-06-06T14:14:38.127Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
