# CreateLaunchTemplate

创建启动模板。将创建一个全新的模板，并自动生成版本号为1的作为默认版本。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/launch-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --launch_template.name
    required    string    body    模板名称
  --dry_run
    optional    boolean    body    预检，只校验权限等初级信息。
  --launch_template.description
    optional    string    body    模板描述
  --launch_template.template_data.auto_recovery
    optional    boolean    body    开启自动恢复
  --launch_template.template_data.availability_zone_id
    optional    string    body    AZ
  --launch_template.template_data.block_device_mappings.[N].attachment.boot_index
    optional    integer    body    盘在虚拟机上的挂载顺序，0表示启动盘
  --launch_template.template_data.block_device_mappings.[N].attachment.delete_on_termination
    optional    boolean    body    卷是否随实例一同释放 默认系统盘设置为true随实例释放，数据盘设置为false不随实例释放
  --launch_template.template_data.block_device_mappings.[N].cmk_id
    optional    string    body    秘钥ID
  --launch_template.template_data.block_device_mappings.[N].encrypted
    optional    boolean    body    是否加密
  --launch_template.template_data.block_device_mappings.[N].source_id
    optional    string    body    虚拟机卷数据源类型：blank, image_id
  --launch_template.template_data.block_device_mappings.[N].source_type
    optional    string    body    卷设备源头类型
  --launch_template.template_data.block_device_mappings.[N].volume_size
    optional    integer    body    卷大小
  --launch_template.template_data.block_device_mappings.[N].volume_type
    optional    string    body    卷类型
  --launch_template.template_data.description
    optional    string    body    描述
  --launch_template.template_data.enterprise_project_id
    optional    string    body    企业项目ID
  --launch_template.template_data.flavor_id
    optional    string    body    规格ID
  --launch_template.template_data.internet_access.publicip.bandwidth.charge_mode
    optional    string    body    计费类型
  --launch_template.template_data.internet_access.publicip.bandwidth.id
    optional    string    body    带宽ID，创建WHOLE类型带宽的弹性IP时可以指定之前的共享带宽创建
  --launch_template.template_data.internet_access.publicip.bandwidth.share_type
    optional    string    body    带宽类型
  --launch_template.template_data.internet_access.publicip.bandwidth.size
    optional    integer    body    带宽大小
  --launch_template.template_data.internet_access.publicip.charging_mode
    optional    string    body    弹性公网IP计费类型
  --launch_template.template_data.internet_access.publicip.delete_on_termination
    optional    boolean    body    EIP是否随实例一同释放
  --launch_template.template_data.internet_access.publicip.publicip_type
    optional    string    body    弹性公网IP类型
  --launch_template.template_data.market_options.market_type
    optional    string    body    计费类型
  --launch_template.template_data.market_options.spot_options.block_duration_minutes
    optional    integer    body    购买的竞价实例时长
  --launch_template.template_data.market_options.spot_options.instance_interruption_behavior
    optional    string    body    竞价实例中断策略，当前支持immediate
  --launch_template.template_data.market_options.spot_options.spot_price
    optional    number    body    用户愿意为竞价实例每小时支付的最高价格
  --launch_template.template_data.metadata.{*}
    optional    string    body    -
  --launch_template.template_data.name
    optional    string    body    名称
  --launch_template.template_data.network_interfaces.[N].attachment.device_index
    optional    integer    body    加载顺序, 0代表主网卡
  --launch_template.template_data.network_interfaces.[N].virsubnet_id
    optional    string    body    子网ID
  --launch_template.template_data.os_profile.enable_monitoring_service
    optional    boolean    body    开启主机监控服务
  --launch_template.template_data.os_profile.iam_agency_name
    optional    string    body    委托名称。实际需要多委托。
  --launch_template.template_data.os_profile.key_name
    optional    string    body    秘钥名称
  --launch_template.template_data.os_profile.user_data
    optional    string    body    注入脚本，会导致请求过大，影响虚拟机表。1. 和密码的使用冲突 2. 超大文本问题。
  --launch_template.template_data.security_group_ids.[N]
    optional    array<string>    body    安全组ID列表。全网卡生效。
  --launch_template.template_data.tag_options.[N].tags.[N].key
    optional    string    body    标签键
  --launch_template.template_data.tag_options.[N].tags.[N].value
    optional    string    body    标签值
  --launch_template.version_description
    optional    string    body    初始第一个版本的版本描述
```

## 请求示例

1. 执行 `hcloud ECS CreateLaunchTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS CreateLaunchTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dry_run": true,
    "launch_template": {
      "description": "value",
      "name": "value",
      "template_data": {
        "auto_recovery": true,
        "availability_zone_id": "value",
        "block_device_mappings": [
          {
            "attachment": {
              "boot_index": 1,
              "delete_on_termination": true
            },
            "cmk_id": "value",
            "encrypted": true,
            "source_id": "value",
            "source_type": "value",
            "volume_size": 1,
            "volume_type": "value"
          }
        ],
        "description": "value",
        "enterprise_project_id": "value",
        "flavor_id": "value",
        "internet_access": {
          "publicip": {
            "bandwidth": {
              "charge_mode": "value",
              "id": "value",
              "share_type": "value",
              "size": 1
            },
            "charging_mode": "value",
            "delete_on_termination": true,
            "publicip_type": "value"
          }
        },
        "market_options": {
          "market_type": "value",
          "spot_options": {
            "block_duration_minutes": 1,
            "instance_interruption_behavior": "value",
            "spot_price": 1
          }
        },
        "metadata": {
          "{*}": "value"
        },
        "name": "value",
        "network_interfaces": [
          {
            "attachment": {
              "device_index": 1
            },
            "virsubnet_id": "value"
          }
        ],
        "os_profile": {
          "enable_monitoring_service": true,
          "iam_agency_name": "value",
          "key_name": "value",
          "user_data": "value"
        },
        "security_group_ids": [
          {}
        ],
        "tag_options": [
          {
            "tags": [
              {
                "key": "value",
                "value": "value"
              }
            ]
          }
        ]
      },
      "version_description": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ECS CreateLaunchTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  launch_template_id
    string    模板id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "launch_template_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
