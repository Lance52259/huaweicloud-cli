# ListNativeResources

查询资源原始数据(HCS云联邦数据同步场景使用)。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/resource/v3.0/native/resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_type_name
    required    string    query    资源类型
  --service_id
    required    string    query    服务类型。
  --domain_id
    optional    string    query    租户ID。
  --ext_primary_key
    optional    string    query    主键。
  --limit
    optional    integer    query    分页查询，每页查询数据条数的最大值，1~500，默认值：10。
  --project_id
    optional    string    query    project ID
  --region_id
    optional    string    query    地域ID。
  --resource_id
    optional    string    query    原始资源ID。
  --start
    optional    integer    query    分页查询的起始位置，默认值为0。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListNativeResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListNativeResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_id": "value",
    "ext_primary_key": "value",
    "limit": 1,
    "project_id": "value",
    "region_id": "value",
    "resource_id": "value",
    "resource_type_name": "value",
    "service_id": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListNativeResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "az_id": "fsp137.type1",
      "cloud_resource_type": "ecs",
      "create_order_no": "20250529111301246913685",
      "create_time": "2025-05-29 11:18:01",
      "create_user_display_name": "xxxx",
      "create_user_id": "f426815f53c14073a2277bfc7500b9d3",
      "create_user_name": "v1_wgy01",
      "domain_id": "72fc33a02ef4459b98e18de06620093e",
      "enterprise_project_id": "1c1f3f21-fccf-4836-ac84-aafcc786825b",
      "enterprise_project_name": "wgy",
      "ep_id": "02a10348-be76-4600-96d1-406eeeb4bab4",
      "expire_date": "2026-05-29 15:59:59",
      "ext_primary_key": "A2974492-8E98-44DE-BC9D-D12A7685001E_CN-GLOBAL-137_",
      "id": "a2974492-8e98-44de-bc9d-d12a7685001e",
      "isDelEpsProResourceRel": false,
      "is_in_recyclebin": false,
      "product_id": "660315f3c4514fb4a1ebaa525da16695",
      "project_id": "547de4713ec040ff9fd30345f188b708",
      "properties": {
        "availability_zone": "fsp137.type1",
        "flavor": "1|1024|1u1g-min",
        "id": "A2974492-8E98-44DE-BC9D-D12A7685001E_CN-GLOBAL-137_",
        "image": "镜像-CentOS_8.0_X86_64|41bb5e2c-0398-48c4-a038-5b5444b37e02",
        "os_type": "Linux",
        "private_ip_address": "xxx",
        "public_ip_address": "",
        "soft_deleted": "false",
        "status": "ACTIVE",
        "user_id": "f426815f53c14073a2277bfc7500b9d3",
        "vpc_id": "e1253f20-96c8-4aa8-9673-1f62c7419cf2"
      },
      "quota_unit": "02a10348-be76-4600-96d1-406eeeb4bab4",
      "region_id": "cn-global-137",
      "resource_name": "ecs-www-0002",
      "resource_owner": "wwww",
      "resource_status": "normal",
      "resource_type_name": "CLOUD_ECS_INSTANCE",
      "service_id": "ecs",
      "tags": {
        "CCE-Cluster-ID": "58b6054d-473e-11f0-8b63-0255ac100092",
        "CCE-Dynamic-Provisioning-Node": "4880196a-4c13-11f0-8b63-0255ac100092",
        "ssss": "c100092",
        "xxxx": "11112"
      },
      "updated_at": "2025-07-03 03:21:21",
      "vdc_id": "f10ab60d-6469-4a32-adf6-64b0d2b101d2"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
