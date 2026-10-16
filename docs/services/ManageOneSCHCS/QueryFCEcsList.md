# QueryFCEcsList

查询弹性云服务器列表，支持弹性云服务器名称、ID、IP模糊过滤查询。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcecs/servers`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    query    云资源池ID。
  --available_zone_id
    optional    string    query    可用分区ID。
  --cluster_id
    optional    string    query    集群ID。
  --is_fresh
    optional    string    query    是否需要同步弹性云服务器列表数据。
  --limit
    optional    integer    query    每页显示的条目数量，有效值为非负整型数(最大值为50)。
  --network_id
    optional    string    query    弹性云服务器所关联的网络ID。
  --server_id
    optional    string    query    弹性云服务器ID。
  --server_ip
    optional    string    query    弹性云服务器网卡ip地址，支持单个IP模糊搜索。
  --server_name
    optional    string    query    弹性云服务器名称，支持模糊搜索。
  --sg_id
    optional    string    query    安全组Id。
  --start
    optional    integer    query    搜索弹性云服务器起始序号，有效值为非负整型数，默认0。
  --status
    optional    string    query    弹性云服务器状态（运行中running，已停止stopped，已休眠hibernated，创建中creating，迁移中migrating，故障error，未知unknown）。
  --tags
    optional    string    query    弹性云服务器标签，支持AND模式查询。
  --user_id
    optional    string    query    USER ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS QueryFCEcsList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS QueryFCEcsList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "available_zone_id": "value",
    "cloud_infra_id": "value",
    "cluster_id": "value",
    "is_fresh": "value",
    "limit": 1,
    "network_id": "value",
    "server_id": "value",
    "server_ip": "value",
    "server_name": "value",
    "sg_id": "value",
    "start": 1,
    "status": "value",
    "tags": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS QueryFCEcsList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "servers": [
    {
      "available_zone_id": "cf604b5c-cfac-44db-afee-1dc090e0e0b9",
      "available_zone_name": "cf604b5c-cfac-44db-afee-1dc090e0e0b9",
      "cd_rom_status": null,
      "cloud_infra_id": "FC_fc-bj-2_192.168.132.121",
      "cluster_id": "urn:sites:310C06F5:clusters:116",
      "cluster_name": null,
      "cpu_quantity_limit": null,
      "cpu_usage_rate": "0.00",
      "create_time": "2019-02-27 04:09:40",
      "description": null,
      "disk_usage_rate": "0.00",
      "flavor": "1,512,20.0",
      "id": "11eabfec-4c0c-4fa7-9efc-9cd0912ab624",
      "ip_v4": "192.168.123.123",
      "ip_v6": "[]",
      "mem_usage_rate": "0.00",
      "name": "ecs-d167-3",
      "nics": [],
      "os_description": null,
      "os_type": null,
      "os_version": 0,
      "password": null,
      "product_id": "5e12eba2b1824d7ebc32c929c72eb0dc",
      "project_id": "629a45d5448b4dfaa0457315a3c44959",
      "region_id": "fc-bj-2",
      "status": "stopped",
      "tenancy": "2019-03-29 15:59:59",
      "tool_install_status": null,
      "tools_version": null,
      "type": null,
      "user_id": "7936d5d8cbad4a2984dec77d85d0a8d9",
      "user_name": null,
      "vm_id": "i-0000010D",
      "vm_spec_info": {
        "cpu_count": 1,
        "cpu_hot_plug": null,
        "cpu_reboot_count": null,
        "mem_hot_plug": null,
        "memory_count": 512,
        "memory_reboot_count": null,
        "support_cpu_hot_plug": false,
        "support_mem_hot_plug": false
      },
      "volumes": []
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
