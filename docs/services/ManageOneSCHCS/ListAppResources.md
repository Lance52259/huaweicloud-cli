# ListAppResources

查询应用下的资源列表。（支持ecs,bms）（已废弃，请使用新接口：/application/v3.1/applications/{application_id}/resources）
** 服务SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| >=99%|
|可用性|Tier2|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|0.5tps|
|TP50请求时延|8000 ms|
|TP99.9请求时延|8000 ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --service_id
    required    string    query    服务类型，如all，ecs，bms等。其中有两个特殊的服务类型：allecs表示查询所有服务类型的ECS, all 表示查询ecs和bms的服务。
  --filter_agent
    optional    string    query    过滤Agent状态的值（not_install，installed，installing，uninstalling，install_failed）。
  --filter_key
    optional    string    query    过滤参数（display_id，resource_name）。
  --filter_value
    optional    string    query    过滤参数的值。
  --limit
    optional    string    query    限制每页显示的条目数量，取值范围1-1000。
  --project_id
    optional    string    query    过滤资源空间。
  --region_id
    optional    string    query    地域ID。
  --start
    optional    string    query    分页查询的起始位置，默认从0开始。
  --status
    optional    string    query    过滤资源状态的值（active，stopped，removed）。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListAppResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAppResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "filter_agent": "value",
    "filter_key": "value",
    "filter_value": "value",
    "limit": "value",
    "project_id": "value",
    "region_id": "value",
    "service_id": "value",
    "start": "value",
    "status": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAppResources --cli-profile=profileName --cli-jsonInput=request.json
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
      "agent_id": "1b8368c8-3189-5732-8e21-079ccf2a1bc8",
      "agent_status": "installed",
      "cloud_infra_id": "FUSION_CLOUD_cn-global-1",
      "cloud_infra_type": "FUSION_CLOUD",
      "created_time": "2020-04-14T01:11:54Z",
      "display_id": "24e637ad-f459-489a-8a9d-d622765b4ae0",
      "flavor_cpu": "2",
      "flavor_ram": "2048",
      "floating_ip": "@127.0.0.1@",
      "id": "3B3BCB9AA9113E84840459142DF68C3D",
      "native_id": "24e637ad-f459-489a-8a9d-d622765b4ae0",
      "os_type": "Linux",
      "os_version": "EulerOS 2.5 64bit",
      "owner_id": "AA3DBE42420A38128197B49151593A50",
      "power_state": "1",
      "private_ips": "@127.0.0.1@",
      "project_id": "b2b723317f1242c0a375eefc48687383",
      "project_name": "yyappvdc",
      "region_id": "cn-global-1",
      "resource_name": "ecs-chenyanjia-0414-0001",
      "resource_type": "CLOUD_VM",
      "service_id": "ecs",
      "status": "active",
      "vdc_id": "c553789d-58f6-40dd-8f5d-81182a321c76",
      "vdc_name": "APPVDC",
      "vm_state": "active"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
