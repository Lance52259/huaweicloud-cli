# ListApprovalProcesses

查询审批流程列表

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/approval/v3.0/processes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --callBackVerifyHostInfo
    optional    string    query    流程对接场景下的对端地址。
  --category
    optional    string    query    流程分类，all-通用，service-服务，application-应用，quota-配额
  --extenal
    optional    string    query    审批流程类型：1代表外部审批、0代表内部审批
  --filter
    optional    string    query    过滤器名称。1~128个字符。支持的过滤器名称：quota，表示用于过滤出适用于配额审批场景的数据。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~50 ，默认值：10。
  --model_id
    optional    string    query    模型id
  --name
    optional    string    query    审批流程的名称。1~128个字符。
  --process_type
    optional    string    query    流程类型：system-固定流程；custom-自定义流程；external-外部流程；externalMo-外部流程ManageOne；externalCustom-外部审批定制系统；internalAndExternalCustom-外部审批定制系统和内部审批。
  --search_key
    optional    string    query    模糊查询关键字。1~128个字符。
  --sort_dir
    optional    string    query    排序方式：asc 升序, desc 降序。
  --sort_key
    optional    string    query    排序字段。
  --start
    optional    string    query    分页查询，起始值，0~1000000，默认值：0。
  --status
    optional    string    query    审批流程的状态。1~36个字符。包含3种状态：草稿、未发布、已发布
  --type
    optional    string    query    新的流程类型过滤参数，system-系统流程，tenant-租户流程，external-外部流程
  --user_name
    optional    string    query    创建人名称。1~128个字符。
  --vdc_id
    optional    string    query    vdc的ID。1~64个字符。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListApprovalProcesses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListApprovalProcesses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "callBackVerifyHostInfo": "value",
    "category": "value",
    "extenal": "value",
    "filter": "value",
    "limit": "value",
    "model_id": "value",
    "name": "value",
    "process_type": "value",
    "search_key": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "status": "value",
    "type": "value",
    "user_name": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListApprovalProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "processes": [
    {
      "create_time": "2018-03-21 12:57:19",
      "description": null,
      "id": "14d451a5-7d98-4c68-b3cd-fc0a6928dc66",
      "level": 3,
      "model_id": "",
      "name": "approval_1",
      "process_step_users": [
        {
          "process_step_id": "06f3e1b0-1859-4274-b812-6d545f125915",
          "step_id": 1,
          "step_users_name": "u_2_szg",
          "vdc_id": "9e5466b0-5f89-44c3-b3d8-7cea3e637503",
          "vdc_name": "vdc_2_hkp"
        },
        {
          "process_step_id": "81ae016c-f3a7-4a45-86c0-83b43378a8b9",
          "step_id": 2,
          "step_users_name": "u_1_gyy",
          "vdc_id": "c5abbf3b-40c9-4bfb-9026-b148ef39482d",
          "vdc_name": "vdc_hkp"
        },
        {
          "process_step_id": "bc359ee4-8597-4066-941d-5ad36d944e52",
          "step_id": 3,
          "step_users_name": "v_u_2_a",
          "vdc_id": "9e5466b0-5f89-44c3-b3d8-7cea3e637503",
          "vdc_name": "vdc_2_hkp"
        }
      ],
      "process_type": "system",
      "status": "published",
      "third_process_id": null,
      "third_system_id": null,
      "update_time": "2018-03-21 12:57:19",
      "user_id": "ac2cd6272ae44c39b183547ec6df745f",
      "user_name": "v_u_2_a",
      "vdc_id": "9e5466b0-5f89-44c3-b3d8-7cea3e637503"
    },
    {
      "create_time": "2018-03-20 06:34:14",
      "description": "Test123",
      "id": "31737c7d-8fde-4c6b-9719-2460b15647bc",
      "level": 1,
      "model_id": "f4648e1e-8fdd-4f0b-bd34-35bd31b94613",
      "name": "Test123",
      "process_step_users": [],
      "process_type": "custom",
      "status": "published",
      "third_process_id": null,
      "third_system_id": null,
      "update_time": "2018-03-20 06:34:14",
      "user_id": "298fa0f04cb743fba0544e9e91769be7",
      "user_name": "hkp_test",
      "vdc_id": "0"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
