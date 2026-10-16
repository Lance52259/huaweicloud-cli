# ListInnerNetworks

查询租户侧指定项目下的VPC对应的内部网络列表。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/networks`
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
  --vpc_id
    required    string    query    VPC ID。
  --id
    optional    string    query    网络ID，支持根据网络ID进行模糊搜索，可选。
  --limit
    optional    string    query    单页查询量，最大为100，可选。
  --name
    optional    string    query    网络名称，支持通过网络名称进行模糊搜索，可选。
  --order
    optional    string    query    排序字段，支持create_time,name，默认为（create_time），可选。
  --order_type
    optional    string    query    排序方式，升序（asc）或降序（desc），默认为降序（desc）可选。
  --start
    optional    string    query    分页查询的起始位置，必须是非负整型数，可选。
  --status
    optional    string    query    网络状态，取值范围：ACTIVE-正常，UNKNOWN-未知。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListInnerNetworks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListInnerNetworks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cloud_infra_id": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "order": "value",
    "order_type": "value",
    "start": "value",
    "status": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListInnerNetworks --cli-profile=profileName --cli-jsonInput=request.json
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
      "cloud_infra_id": "FC_cn-global-2_192.168.132.121",
      "create_time": "1548724046413",
      "description": "29hao",
      "dvs_id": "1",
      "dvs_name": "ManagementDVS",
      "dvs_urn": "urn:sites:310C06F5:dvswitchs:1",
      "id": "4c267bbd-5be6-4905-a03c-de9990dcbe02",
      "ip_bcst_suppress": 0,
      "is_calc_tcp_check_sum": false,
      "is_dhcp_isolation": false,
      "is_ip_mac_bind": false,
      "name": "abc123",
      "pg_urn": "urn:sites:310C06F5:dvswitchs:1:portgroups:94",
      "qos": null,
      "type": "INTERNAL",
      "vlan_id": "0",
      "vlan_range": null,
      "vpc_id": "bb1a824a-79a8-467d-a3b5-99b767c8cc35",
      "vsp_num": 0
    },
    {
      "cloud_infra_id": "FC_cn-global-2_192.168.132.121",
      "create_time": "1548724105880",
      "description": "29hao",
      "dvs_id": "1",
      "dvs_name": "ManagementDVS",
      "dvs_urn": "urn:sites:310C06F5:dvswitchs:1",
      "id": "8bb0fd8e-edb6-4e80-9418-a0617d4f761b",
      "ip_bcst_suppress": 0,
      "is_calc_tcp_check_sum": false,
      "is_dhcp_isolation": false,
      "is_ip_mac_bind": false,
      "name": "abc123",
      "pg_urn": "urn:sites:310C06F5:dvswitchs:1:portgroups:95",
      "qos": null,
      "type": "INTERNAL",
      "vlan_id": "0",
      "vlan_range": null,
      "vpc_id": "bb1a824a-79a8-467d-a3b5-99b767c8cc35",
      "vsp_num": 0
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
