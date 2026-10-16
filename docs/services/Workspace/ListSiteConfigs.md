# ListSiteConfigs

用于查询站点信息的接口。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sites`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone_id
    optional    string    query    可用区。
  --site_type
    optional    string    query    站点类型，支持CENTER、IES。
```

## 请求示例

```bash
hcloud Workspace ListSiteConfigs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  site_infos.[N].site_id
    string    站点id。
  site_infos.[N].site_name
    string    站点名字。
  site_infos.[N].site_type
    string    配置状态。
    - CENTER： 中心初始化
    - IES： 边缘初始化
  site_infos.[N].project_id
    string    项目ID。
  site_infos.[N].status
    string    站点状态。
  site_infos.[N].create_time
    string    创建时间。
  site_infos.[N].network_config.vpc_id
    string    VPC ID。
  site_infos.[N].network_config.vpc_name
    string    VPC名称。
  site_infos.[N].network_config.subnet_ids.[N]
    array<string>    业务子网，可以指定返回的网络ID订购桌面。
  site_infos.[N].network_config.management_subnet_cidr
    string    后端管理组件占用的子网网段。
  site_infos.[N].network_config.management_node_subnet_id
    string    subnet_ids所返回的业务子网中,被管理节点所占用的子网id。
  site_infos.[N].network_config.vpc_config_infos.[N].used_subnet_ids.[N]
    array<string>    已使用的子网信息。
  site_infos.[N].network_config.vpc_config_infos.[N].vpc_id
    string    VPC ID。
  site_infos.[N].network_config.vpc_config_infos.[N].subnet_ids.[N]
    array<string>    子网ID列表。
  site_infos.[N].network_config.vpc_config_infos.[N].default_access_vpc
    boolean    是否为默认接入VPC。
  site_infos.[N].network_config.dc_vnc_ip
    string    自定义的专线VNC地址。
  total_count
    integer    站点总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "site_infos": [
    {
      "project_id": "902b906e372241fe9b4e2e7280d64613",
      "site_id": "22033f05-b7e1-44c4-a45f-630aa8acc42c",
      "site_name": "华为云中心站",
      "site_type": "CENTER",
      "status": "openSuccess"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
