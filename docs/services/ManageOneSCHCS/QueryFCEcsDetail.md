# QueryFCEcsDetail

查询弹性云服务器详情，返回弹性云服务器挂载的云硬盘，网卡等详细信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcecs/servers/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --id
    required    string    path    弹性云服务器资源ID。
  --cloud_infra_id
    required    string    query    云资源池ID
  --level
    optional    integer    query    弹性云服务器资源信息等级，等级有（0：返回常用基本信息，1：在0的基础上加弹性云服务器cpu支持最大限制），默认0。(预留字段)
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS QueryFCEcsDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS QueryFCEcsDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "level": 1
  }
}
```

```bash
hcloud ManageOneSCHCS QueryFCEcsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server": {
    "available_zone_id": "cf604b5c-cfac-44db-afee-1dc090e0e0b9",
    "available_zone_name": "cf604b5c-cfac-44db-afee-1dc090e0e0b9",
    "cd_rom_status": "empty",
    "cloud_infra_id": "FC_fc-bj-2_192.168.132.121",
    "cluster_id": "urn:sites:310C06F5:clusters:116",
    "cluster_name": "ManagementCluster",
    "cpu_quantity_limit": 32,
    "cpu_usage_rate": "0.00",
    "create_time": "2019-02-27 01:54:49",
    "description": "",
    "disk_usage_rate": "0.00",
    "flavor": "1,512,20.0",
    "id": "11eabfec-4c0c-4fa7-9efc-9cd0912ab624",
    "ip_v4": "192.168.123.123;",
    "ip_v6": "",
    "mem_usage_rate": "0.00",
    "name": "ecs-d167-3",
    "nics": [
      {
        "float_ips": [
          "192.168.123.123"
        ],
        "id": "0",
        "ip": "192.168.123.123",
        "ip_check_result": null,
        "ipv6s": [],
        "mac": "28:6e:d4:88:c7:55",
        "name": "Network Adapter 0",
        "network_id": "0b85aba0-dc12-4777-a9f2-1a519e32b653",
        "network_name": "network_ec36",
        "network_type": "INTERNAL",
        "nic_type": "0",
        "port_group_urn": "urn:sites:310C06F5:dvswitchs:1:portgroups:213",
        "sg_info": [
          {
            "enable_security_group": true,
            "sg_id": "fcf6b5ad-7722-4597-8ec7-eb627cd3b777",
            "sg_name": "wuliang"
          }
        ],
        "vpc_id": "ee18174e-3fef-46b4-8ef7-03548d574dfb"
      }
    ],
    "os_description": "Windows Server 2008 DataCenter SP2 32bit",
    "os_type": "Windows",
    "os_version": 231,
    "password": "******",
    "product_id": "5e12eba2b1824d7ebc32c929c72eb0dc",
    "project_id": "629a45d5448b4dfaa0457315a3c44959",
    "region_id": "fc-bj-2",
    "status": "stopped",
    "tenancy": "2019-03-29 15:59:59",
    "tool_install_status": "empty",
    "tools_version": "2.5.0.147",
    "type": "0",
    "user_id": "7936d5d8cbad4a2984dec77d85d0a8d9",
    "user_name": null,
    "vm_id": "i-0000010D",
    "vm_spec_info": {
      "cpu_count": 1,
      "cpu_hot_plug": 1,
      "cpu_reboot_count": 1,
      "mem_hot_plug": 0,
      "memory_count": 512,
      "memory_reboot_count": 512,
      "support_cpu_hot_plug": true,
      "support_mem_hot_plug": true
    },
    "volumes": [
      {
        "config_type": "0",
        "id": "9f1176e2-9e34-46cf-a091-2ec58ce321fa",
        "indep_disk": false,
        "is_system_volume": true,
        "name": "i-0000010D-vda",
        "sequence_num": 1,
        "size": 20,
        "status": "attached",
        "type": "normal",
        "vm_used_size": 0,
        "vol_used_size": 0,
        "volume_type": "0"
      }
    ]
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
