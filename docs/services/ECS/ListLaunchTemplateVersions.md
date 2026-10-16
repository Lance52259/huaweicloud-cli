# ListLaunchTemplateVersions

根据用户请求条件从数据库筛选、查询启动模板的版本相关信息，支持按照image_id和flavor_id进行过滤。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/launch-template-versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flavor_id
    optional    string    query    规格id
  --image_id
    optional    string    query    镜像id
  --launch_template_id
    optional    string    query    模板id
  --limit
    optional    integer    query    max number of resources to return
  --marker
    optional    string    query    next page resource index id
  --version
    optional    array<integer>    query    版本
```

## 请求示例

1. 执行 `hcloud ECS ListLaunchTemplateVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ListLaunchTemplateVersions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "flavor_id": "value",
    "image_id": "value",
    "launch_template_id": "value",
    "limit": 1,
    "marker": "value",
    "version": [
      "value1"
    ]
  }
}
```

```bash
hcloud ECS ListLaunchTemplateVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  launch_template_versions.[N].template_data.flavor_id
    string    规格ID
  launch_template_versions.[N].template_data.name
    string    名称
  launch_template_versions.[N].template_data.description
    string    描述
  launch_template_versions.[N].template_data.availability_zone_id
    string    AZ
  launch_template_versions.[N].template_data.enterprise_project_id
    string    企业项目ID
  launch_template_versions.[N].template_data.auto_recovery
    boolean    开启自动恢复
  launch_template_versions.[N].template_data.os_profile.key_name
    string    秘钥名称
  launch_template_versions.[N].template_data.os_profile.user_data
    string    注入脚本，会导致请求过大，影响虚拟机表。1. 和密码的使用冲突 2. 超大文本问题。
  launch_template_versions.[N].template_data.os_profile.iam_agency_name
    string    委托名称。实际需要多委托。
  launch_template_versions.[N].template_data.os_profile.enable_monitoring_service
    boolean    开启主机监控服务
  launch_template_versions.[N].template_data.security_group_ids.[N]
    array<string>    安全组ID列表。全网卡生效。
  launch_template_versions.[N].template_data.network_interfaces.[N].virsubnet_id
    string    子网ID
  launch_template_versions.[N].template_data.network_interfaces.[N].attachment.device_index
    integer    加载顺序, 0代表主网卡
  launch_template_versions.[N].template_data.block_device_mappings.[N].source_id
    string    虚拟机卷数据源类型：blank, image_id
  launch_template_versions.[N].template_data.block_device_mappings.[N].source_type
    string    卷设备源头类型
  launch_template_versions.[N].template_data.block_device_mappings.[N].encrypted
    boolean    是否加密
  launch_template_versions.[N].template_data.block_device_mappings.[N].cmk_id
    string    秘钥ID
  launch_template_versions.[N].template_data.block_device_mappings.[N].volume_type
    string    卷类型
  launch_template_versions.[N].template_data.block_device_mappings.[N].volume_size
    integer    卷大小
  launch_template_versions.[N].template_data.block_device_mappings.[N].attachment.boot_index
    integer    盘在虚拟机上的挂载顺序，0表示启动盘
  launch_template_versions.[N].template_data.block_device_mappings.[N].attachment.delete_on_termination
    boolean    卷是否随实例一同释放 默认系统盘设置为true随实例释放，数据盘设置为false不随实例释放
  launch_template_versions.[N].template_data.market_options.market_type
    string    计费类型
  launch_template_versions.[N].template_data.market_options.spot_options.spot_price
    number    用户愿意为竞价实例每小时支付的最高价格
  launch_template_versions.[N].template_data.market_options.spot_options.block_duration_minutes
    integer    购买的竞价实例时长
  launch_template_versions.[N].template_data.market_options.spot_options.instance_interruption_behavior
    string    竞价实例中断策略，当前支持immediate
  launch_template_versions.[N].template_data.internet_access.publicip.publicip_type
    string    弹性公网IP类型
  launch_template_versions.[N].template_data.internet_access.publicip.charging_mode
    string    弹性公网IP计费类型
  launch_template_versions.[N].template_data.internet_access.publicip.bandwidth.share_type
    string    带宽类型
  launch_template_versions.[N].template_data.internet_access.publicip.bandwidth.size
    integer    带宽大小
  launch_template_versions.[N].template_data.internet_access.publicip.bandwidth.charge_mode
    string    计费类型
  launch_template_versions.[N].template_data.internet_access.publicip.bandwidth.id
    string    带宽ID，创建WHOLE类型带宽的弹性IP时可以指定之前的共享带宽创建
  launch_template_versions.[N].template_data.internet_access.publicip.delete_on_termination
    boolean    EIP是否随实例一同释放
  launch_template_versions.[N].template_data.metadata.{*}
    string    -
  launch_template_versions.[N].template_data.tag_options.[N].tags.[N].key
    string    标签键
  launch_template_versions.[N].template_data.tag_options.[N].tags.[N].value
    string    标签值
  launch_template_versions.[N].version_number
    integer    版本号
  launch_template_versions.[N].version_id
    string    版本id
  launch_template_versions.[N].version_description
    string    版本描述
  launch_template_versions.[N].created_at
    string    创建时间
  launch_template_versions.[N].launch_template_id
    string    模板id
  page_info.next_marker
    string    -
  page_info.previous_marker
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "launch_template_versions": [
    {
      "created_at": "XXXXX-XX-XX",
      "launch_template_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
      "template_data": {
        "auto_recovery": false,
        "availability_zone_id": "az1.dc1",
        "block_device_mappings": [
          {
            "attachment": {
              "boot_index": 0,
              "delete_on_termination": false
            },
            "cmk_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
            "encrypted": false,
            "source_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
            "source_type": "image",
            "volume_size": 40,
            "volume_type": "SATA"
          }
        ],
        "description": "test server",
        "enterprise_project_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
        "flavor_id": "c1.2xlarge.2",
        "internet_access": {
          "publicip": {
            "bandwidth": {
              "charge_mode": "traffic",
              "id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
              "share_type": "PER",
              "size": 2
            },
            "charging_mode": "postPaid",
            "delete_on_termination": false,
            "publicip_type": "5_bgp"
          }
        },
        "market_options": {
          "market_type": "postpaid",
          "spot_options": {
            "block_duration_minutes": 60,
            "instance_interruption_behavior": "immediate",
            "spot_price": 3.5
          }
        },
        "metadata": {
          "{*}": "string"
        },
        "name": "new-server",
        "network_interfaces": [
          {
            "attachment": {
              "device_index": 0
            },
            "virsubnet_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67"
          }
        ],
        "os_profile": {
          "enable_monitoring_service": false,
          "iam_agency_name": "new-agency",
          "key_name": "new-key",
          "user_data": "XXXXXXXXXXXXXXXX"
        },
        "security_group_ids": [
          "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67"
        ],
        "tag_options": [
          {
            "tags": [
              {
                "key": "tag-key",
                "value": "tag-value"
              }
            ]
          }
        ]
      },
      "version_description": "this template version is used for XXXXXX",
      "version_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
      "version_number": 2
    }
  ],
  "page_info": {
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
