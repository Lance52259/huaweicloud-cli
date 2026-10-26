# ListInnerNetworks

查询租户侧指定项目下的VPC对应的内部网络列表。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/networks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListInnerNetworks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListInnerNetworks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListInnerNetworks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
