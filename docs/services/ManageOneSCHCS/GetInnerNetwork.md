# GetInnerNetwork

根据指定ID查询内部网络详情。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/networks/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --id
    required    string    path    网络ID。
  --cloud_infra_id
    required    string    query    云资源池ID。
  --vpc_id
    required    string    query    VPC ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS GetInnerNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS GetInnerNetwork --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS GetInnerNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_infra_id": "FC_cn-global-2_192.168.132.121",
  "create_time": "1548801834599",
  "description": "desc",
  "dvs_id": "1",
  "dvs_name": "ManagementDVS",
  "dvs_urn": "urn:sites:310C06F5:dvswitchs:1",
  "id": "e3145c7a-201c-45ff-b16d-4e3dc4d9501c",
  "ip_bcst_suppress": 0,
  "is_calc_tcp_check_sum": false,
  "is_dhcp_isolation": false,
  "is_ip_mac_bind": false,
  "name": "network_f5a6",
  "pg_urn": "urn:sites:310C06F5:dvswitchs:1:portgroups:104",
  "qos": {
    "accept_average_bandwidth": 4000,
    "accept_burst_size": 4000,
    "accept_max_bandwidth": 4000,
    "id": "e7a12b71-e8e9-4b73-9d25-8b90e3dfc9d4",
    "name": "qos-7cca_pj",
    "priority": 2,
    "send_average_bandwidth": 4000,
    "send_burst_size": 4000,
    "send_max_bandwidth": 4000
  },
  "type": "INTERNAL",
  "vlan_id": "1245",
  "vlan_range": null,
  "vpc_id": "e18505e3-ffe4-4fc4-8ad8-3bef2d27d4cd",
  "vsp_num": 0
}
```

## 常见错误码

该云服务暂无内置错误码数据。
