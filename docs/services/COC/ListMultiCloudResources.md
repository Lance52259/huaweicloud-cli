# ListMultiCloudResources

查询用户在云厂商中的资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/multicloud-resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    最大的返回数量。
  --vendor
    required    string    query    云厂商。
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
  --name_list
    optional    array<string>    query    资源名称。
  --region_id_list
    optional    array<string>    query    region id列表。
  --resource_id_list
    optional    array<string>    query    资源id列表。
  --type
    optional    string    query    资源类型。
```

## 请求示例

1. 执行 `hcloud COC ListMultiCloudResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListMultiCloudResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "name_list": [
      "value1"
    ],
    "region_id_list": [
      "value1"
    ],
    "resource_id_list": [
      "value1"
    ],
    "type": "value",
    "vendor": "value"
  }
}
```

```bash
hcloud COC ListMultiCloudResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    CMDB生成uuid。
  data.[N].resource_id
    string    在云厂商上存的资源id。
  data.[N].name
    string    资源名称。
  data.[N].vendor
    string    云厂商。
  data.[N].type
    string    资源类型。
  data.[N].datasource
    string    云厂商账户id。
  data.[N].region_id
    string    regionId。
  data.[N].zone_id
    string    **参数解释：**
    可用区id。
    **取值范围：**
    不涉及。
  data.[N].agent_id
    string    **参数解释：**
    uniagent的id值。
    **取值范围：**
    不涉及。
  data.[N].agent_state
    string    **参数解释：**
    uniagent的状态。
    **取值范围：**
    - ONLINE：运行中。
    - OFFLINE：异常。
    - INSTALLING：安装中。
    - FAILED：安装失败。
    - UNINSTALLED：已卸载。
    - null：未安装。
  data.[N].properties.{*}
    object    资源详细属性。
  data.[N].ingest_properties.{*}
    string    **参数解释：**
    采集属性。
    **取值范围：**
    不涉及。
  data.[N].inner_ip
    string    **参数解释：**
    资源内网ip。
    **取值范围：**
    不涉及。
  data.[N].is_associate_group
    boolean    **参数解释：**
    是否已被指定分组关联。
    **取值范围：**
    - true：已被指定分组关联。
    - false：未被指定分组关联。
  data.[N].associated_group_list.[N]
    array<string>    **参数解释：**
    资源所关联的分组信息组成的列表。
    **取值范围：**
    不涉及。
  data.[N].create_time
    string    资源创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"data\": [\n        {\n            \"id\": \"67f63e96a9f251796893d89e\",\n            \"resource_id\": \"d10f6da7-766e-4c2a-8897-5b690077485f\",\n            \"name\": \"cmdb-ECS-f02\",\n            \"vendor\": \"ALI\",\n            \"type\": \"ACS::ECS::Instance\",\n            \"datasource\": \"1954412127341504\",\n            \"region_id\": \"cn-hangzhou\",\n            \"zone_id\": \"\",\n            \"agent_id\": null,\n            \"agent_state\": null,\n            \"inner_ip\": null,\n            \"properties\": {\n                \"ip_addresses\": [\n                    \"192.168.3.134\"\n                ],\n                \"tags\": []\n            },\n            \"ingest_properties\": {\n                \"vpc_id\": \"7a7087df-cca1-4fab-9aae-c2105a1a49fb\",\n                \"version\": \"1.1.8.1\",\n                \"os\": \"HCE\",\n                \"os_release\": \"Huawei Cloud EulerOS release 2.0 (West Lake)\"\n            },\n            \"is_associate_group\": null,\n            \"associated_group_list\": null,\n            \"create_time\": \"2025-05-09T08:11:00.000+00:00\"\n        },\n        {\n            \"id\": \"67f62e96a9f251796893d89e\",\n            \"resource_id\": \"36d01f3d-e9ab-85ff-8625-36f31daa5ca3\",\n            \"name\": \"cmdb-f512-f01\",\n            \"vendor\": \"ALI\",\n            \"type\": \"ACS::ECS::Instance\",\n            \"datasource\": \"1954412127341504\",\n            \"region_id\": \"cn-hangzhou\",\n            \"zone_id\": \"\",\n            \"agent_id\": \"a9a618e6f10a49a68e0129b41a4bdcb6\",\n            \"agent_state\": \"ONLINE\",\n            \"inner_ip\": \"192.168.164.174\",\n            \"properties\": {\n                \"ip_addresses\": [\n                    \"192.168.164.174\",\n                    \"192.168.167.135\"\n                ],\n                \"tags\": []\n            },\n            \"ingest_properties\": {\n                \"vpc_id\": \"5c9e53dc-c927-4c80-ac36-fb044206d18e\",\n                \"version\": \"1.1.8.3\",\n                \"os\": \"Euler\",\n                \"os_release\": \"EulerOS release 2.0 (SP2)\"\n            },\n            \"is_associate_group\": null,\n            \"associated_group_list\": null,\n            \"create_time\": \"2025-05-09T08:11:00.000+00:00\"\n        },\n        {\n            \"id\": \"67f53e96a9f251796893d89e\",\n            \"resource_id\": \"a7743980-f491-4099-b138-c0fed30eec82\",\n            \"name\": \"cmdb-ipv6\",\n            \"vendor\": \"ALI\",\n            \"type\": \"ACS::ECS::Instance\",\n            \"datasource\": \"1954412127341504\",\n            \"region_id\": \"cn-hangzhou\",\n            \"zone_id\": \"\",\n            \"agent_id\": null,\n            \"agent_state\": null,\n            \"inner_ip\": null,\n            \"properties\": {\n                \"ip_addresses\": [\n                    \"192.168.0.149\",\n                    \"2407:c080:11f0:a10:73cc:5fee:78f3:8243\"\n                ],\n                \"tags\": []\n            },\n            \"ingest_properties\": {\n                \"vpc_id\": null\n            },\n            \"is_associate_group\": null,\n            \"associated_group_list\": null,\n            \"create_time\": \"2025-05-09T08:11:00.000+00:00\"\n        },\n        {\n            \"id\": \"77f53e96a9f354796893d89e\",\n            \"resource_id\": \"3a7367be-ff7e-4c37-a13e-3254454c24e6\",\n            \"name\": \"cmdb-ipv6-529fa02\",\n            \"vendor\": \"ALI\",\n            \"type\": \"ACS::ECS::Instance\",\n            \"datasource\": \"1954412127341504\",\n            \"region_id\": \"cn-hangzhou\",\n            \"zone_id\": \"\",\n            \"agent_id\": null,\n            \"agent_state\": null,\n            \"inner_ip\": null,\n            \"properties\": {\n                \"ip_addresses\": [\n                    \"192.168.66.247\",\n                    \"2407:c080:11f0:68c:731d:696d:76e1:da1a\"\n                ],\n                \"tags\": []\n            },\n            \"ingest_properties\": null,\n            \"is_associate_group\": null,\n            \"associated_group_list\": null,\n            \"create_time\": \"2025-05-09T08:11:00.000+00:00\"\n        }\n    ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
