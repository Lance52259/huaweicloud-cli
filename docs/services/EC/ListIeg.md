# ListIeg

查询租户智能企业网关列表

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID
  --enterprise_project_id.[N]
    optional    array<string>    query    企业项目id
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    marker标识，请求此marker之后的数据
```

## 请求示例

1. 执行 `hcloud EC ListIeg --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC ListIeg --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud EC ListIeg --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "intelligent_enterprise_gateways": [
    {
      "area_id": "china",
      "bind_ecn": "49353b6e-4d38-4768-92c9-22ee3f7d2e12",
      "created_at": "2023-07-17T07:47:35.681Z",
      "domain_id": "b3c2764feb9645b395cdf899169f86fc",
      "enterprise_project_id": "0",
      "equipment_infos": [
        {
          "active_at": "2023-07-26T03:48:59.714Z",
          "cloud_access_status": "UNBIND",
          "esn": "21500104832SMB507357",
          "go_live_at": null,
          "ha_type": "Active",
          "id": "d7cca0e6-6203-41d7-abc6-b92ee043f18b",
          "ieg_id": "88eb2dc8-4997-448a-bf8c-45df1b3e3e59",
          "name": "equipment-0afe",
          "start_up_at": "2022-12-20T11:46:34Z",
          "status": "ACTIVATED",
          "type": "standard",
          "version": "test-version"
        }
      ],
      "equipment_type": "standard",
      "frozen_effect": 0,
      "high_availability": "single",
      "id": "88eb2dc8-4997-448a-bf8c-45df1b3e3e59",
      "name": "ieg-5c1a",
      "order_id": "CS2307171547SZKKG",
      "product_id": "OFFI862240918276292608",
      "project_id": "4719047425034edc848b98781092d16c",
      "status": "ONLINE",
      "updated_at": "2023-07-17T07:47:35.681Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "2023-06-15T06:17:04.653Z"
  },
  "total_count": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
