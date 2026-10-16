# ListPoolDesktopsDetail

该接口用于查询桌面池下的桌面信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktop-pools/{{pool_id}}/desktops`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
  --availability_zone
    optional    string    query    查询可用区。
  --charge_mode
    optional    string    query    计费模式，0：包周期，1：按需。
  --computer_name
    optional    string    query    桌面名。
  --computer_names
    optional    array<string>    query    桌面名列表。
  --desktop_id
    optional    array<string>    query    桌面ID。
  --desktop_ip
    optional    string    query    桌面IP地址。
  --desktop_type
    optional    string    query    桌面类型，为空时查所有桌面。
    - DEDICATED：普通桌面，包括专享桌面、专属桌面等
    - POOLED：池桌面，即桌面池里的桌面
  --domain_status
    optional    integer    query    加域状态。|-
    1 正常。
    2 脱域。
    3 未上报。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --image_id
    optional    string    query    镜像ID。
  --in_maintenance_mode
    optional    boolean    query    按照维护模式过滤。
  --inconsistent_type
    optional    string    query    通过该类型过滤出与桌面池规格类型不一致的桌面
    - PRODUCT_ID: 查找productID与桌面池套餐ID不一致的桌面
    - IMAGE_ID: 查找imageID与桌面池镜像ID不一致的桌面
    - DISK_NUM: 查找数据盘数量与桌面池配置不一致的桌面
    - DISK_SIZE: 查找磁盘累加容量与桌面池配置不一致的桌面
  --is_share_desktop
    optional    boolean    query    是否为协同桌面。
  --is_support_internet
    optional    boolean    query    是否支持上网。
  --isolated
    optional    boolean    query    动态池桌面隔离状态：false表示未隔离，true表示已隔离。
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。取值范围0-100，默认值是10。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --sort_field
    optional    string    query    排序字段名称，需要结合sort_type字段一起使用。
    - created 创建时间。
    - computer_name 桌面名称。
  --sort_type
    optional    string    query    排序类型，默认升序，需要结合sort_field字段一起使用。
    - ASC 升序。
    - DESC 降序。
  --status
    optional    string    query    桌面状态。
    
    - ACTIVE：运行中。
    - SHUTOFF：关机。
    - ERROR：异常。
    - HIBERNATED：休眠。
  --subnet_id
    optional    string    query    桌面的子网ID。
  --tag
    optional    string    query    桌面的标签。样例：
    
    - key1=value1。
    - key1=value1，key2=value2。
  --user_attached
    optional    boolean    query    是否分配了用户。
  --user_name
    optional    string    query    桌面所属用户，当传user_names时，本字段不生效。
  --user_names
    optional    array<string>    query    桌面所属用户，批量筛选，最多不超过100个用户。
```

## 请求示例

1. 执行 `hcloud Workspace ListPoolDesktopsDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListPoolDesktopsDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "pool_id": "value",
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "charge_mode": "value",
    "computer_name": "value",
    "computer_names": [
      "value1"
    ],
    "desktop_id": [
      "value1"
    ],
    "desktop_ip": "value",
    "desktop_type": "value",
    "domain_status": 1,
    "enterprise_project_id": "value",
    "image_id": "value",
    "in_maintenance_mode": true,
    "inconsistent_type": "value",
    "is_share_desktop": true,
    "is_support_internet": true,
    "isolated": true,
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "status": "value",
    "subnet_id": "value",
    "tag": "value",
    "user_attached": true,
    "user_name": "value",
    "user_names": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListPoolDesktopsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pool_desktops.[N]
    array<string>    池桌面详情。
  total_count
    integer    桌面总数。
  on_demand_desktops_num
    integer    按需桌面总数。
  period_desktops_num
    integer    包周期桌面总数。
  on_demand_free_image_desktops_num
    integer    按需免费镜像桌面总数。
  on_demand_charge_image_desktops_num
    integer    按需收费镜像桌面总数。
  period_free_image_desktops_num
    integer    包周期免费镜像桌面总数。
  period_charge_image_desktops_num
    integer    包周期收费镜像桌面总数。
  inconsistent_type
    string    通过该类型过滤出与桌面池规格类型不一致的桌面
    - product_id: 查找productID与桌面池套餐ID不一致的桌面
    - image_id: 查找imageID与桌面池镜像ID不一致的桌面
    - disk_num: 查找数据盘数量与桌面池配置不一致的桌面
    - disk_size: 查找磁盘累加容量与桌面池配置不一致的桌面
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "on_demand_desktops_num": 1,
  "period_desktops_num": 0,
  "pool_desktops": [
    {
      "addresses": {
        "06f0647b-b3da-439d-bfb2-4cb13da322d9": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:ea:6d:b5",
            "OS-EXT-IPS:type": "fixed",
            "addr": "172.17.148.220",
            "version": "4"
          }
        ],
        "f642bf0e-a8ed-4099-9d6f-bd138efefeb9": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:98:4a:0c",
            "OS-EXT-IPS:type": "fixed",
            "addr": "10.1.228.227",
            "version": "4"
          }
        ]
      },
      "attach_state": "UNATTACH",
      "availability_zone": "cn-north-7c",
      "bill_resource_id": "ffb9a973-da80-4f58-9f71-5c83c229b3f9",
      "computer_name": "desktop-mwaxmga",
      "created": "2025-05-22T09:48:55.864Z",
      "data_volumes": [
        {
          "bill_resource_id": "14289779-6668-402a-9cfb-2218a4b95507",
          "create_time": "2025-05-22T09:48:47.378Z",
          "device": "/dev/sdb",
          "display_name": "desktop-mwaxmga-volume-0001",
          "id": "f4fe25e536f111f0ade6fa163e5a5e29",
          "resource_spec_code": "workspace.volume.high",
          "size": 10,
          "type": "SAS",
          "volume_id": "14289779-6668-402a-9cfb-2218a4b95507"
        }
      ],
      "desktop_id": "ffb9a973-da80-4f58-9f71-5c83c229b3f9",
      "desktop_type": "POOLED",
      "enterprise_project_id": "0",
      "flavor": {
        "id": "c7.large.2",
        "links": []
      },
      "in_maintenance_mode": false,
      "inconsistent_types": [],
      "internet_mode_list": [
        "WORKSPACE_BANDWIDTH"
      ],
      "ip_addresses": [
        "172.16.11.116",
        "172.26.204.142"
      ],
      "ipv4": "172.16.11.116",
      "ipv6": "",
      "is_attaching_eip": false,
      "is_support_internet": true,
      "login_status": "REGISTERED",
      "metadata": {
        "bill_resource_id": "ffb9a973-da80-4f58-9f71-5c83c229b3f9.workspace",
        "charging_mode": "0",
        "desktop_os_version": "Version2009(OS Build 19041.1288)",
        "image_name": "WKS_WIN1064_UserImage",
        "metering.image_id": "cc3bbc0b-9441-461b-b80b-48c52f3aed08",
        "metering.resourcespeccode": "c7.large.2.win",
        "metering.resourcetype": "1",
        "os_bit": "64",
        "os_type": "Windows"
      },
      "os_host_name": "desktop-mwaxmga",
      "os_version": "Version2009(OS Build 19041.1288)",
      "product": {
        "architecture": "x86",
        "charge_mode": "1",
        "cloud_service_type": "hws.service.type.vdi",
        "contain_data_disk": false,
        "cpu": "2",
        "descriptions": "尊享办公|2核|4GB内存",
        "flavor_id": "c7.large.2",
        "is_gpu": false,
        "memory": "4096",
        "package_type": "ultimate",
        "product_id": "workspace.x86.ultimate.large2",
        "resource_type": "hws.resource.type.workspace.desktop",
        "status": "normal",
        "system_disk_size": "140",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "product_id": "workspace.x86.ultimate.large2",
      "root_volume": {
        "bill_resource_id": "c6367195-1231-49e4-bb89-c2201d4c1986",
        "create_time": "2025-05-22T09:48:47.366Z",
        "device": "/dev/sda",
        "display_name": "desktop-mwaxmga-volume-0000",
        "id": "f4fc32db36f111f0ade6fa163e5a5e29",
        "resource_spec_code": "workspace.volume.high",
        "size": 80,
        "type": "SAS",
        "volume_id": "c6367195-1231-49e4-bb89-c2201d4c1986"
      },
      "sid": "4f65a743-283c-4612-bce4-7d4c9a9c3bfe",
      "site_name": "华为云中心站",
      "site_type": "CENTER",
      "status": "ACTIVE",
      "subnet_id": "c7f30df4-f3ac-4807-9599-18950b05455f",
      "tags": [],
      "task_status": "",
      "user_group_list": [],
      "user_list": []
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
