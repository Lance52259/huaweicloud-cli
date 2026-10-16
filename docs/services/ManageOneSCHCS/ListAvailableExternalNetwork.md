# ListAvailableExternalNetwork

查询VDC下已分配的外部网络。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/available-external-networks/allocation`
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
  --vdc_id
    required    string    query    VDC ID。
  --id
    optional    string    query    过滤参数id。
  --limit
    optional    integer    query    分页参数limit，范围为正整数。
  --name
    optional    string    query    过滤参数名称。
  --start
    optional    integer    query    分页参数start，范围为非负整数。
  --status
    optional    string    query    过滤参数状态。网络状态有：ACTIVE-正常，UNKNOWN-未知。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListAvailableExternalNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAvailableExternalNetwork --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cloud_infra_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "start": 1,
    "status": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAvailableExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "networks": [
    {
      "cloud_infra_id": null,
      "create_time": null,
      "description": "",
      "dvs_name": "mgr_cluster2",
      "dvs_urn": "urn:sites:310C06F5:dvswitchs:4",
      "id": "dc042cdf-1c31-4133-a2ba-7ff095df576b",
      "ip_bcst_suppress": null,
      "is_calc_tcp_check_sum": false,
      "is_dhcp_isolation": false,
      "is_ip_mac_bind": false,
      "is_used": false,
      "name": "external_net_1507",
      "pg_urn": null,
      "priority": null,
      "rx_burst_size": null,
      "rx_limit": null,
      "rx_peak_limit": null,
      "status": "ACTIVE",
      "tx_burst_size": null,
      "tx_limit": null,
      "tx_peak_limit": null,
      "tx_reserve": null,
      "tx_weight": null,
      "vlan_id": 8,
      "vlan_range": null,
      "vpc_id": null,
      "vsp_num": null
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
