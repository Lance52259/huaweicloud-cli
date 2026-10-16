# ListModels

查询资源类型列表

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/access-cfg/v3.1/resource/models`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --display_name
    optional    string    query    资源类型名称
  --expect_fields
    optional    boolean    query    返回属性列表：name,display_name,service_id,description
  --limit
    optional    integer    query    指定返回的记录数，默认返回100条记录
  --name
    optional    string    query    资源类型
  --query_type
    optional    string    query    查询类型，有best，multiple
  --region_id
    optional    string    query    区域id
  --service_id
    optional    string    query    云服务id
  --start
    optional    integer    query    分页查询的起始位置，默认从0开始
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListModels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListModels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "display_name": "value",
    "expect_fields": true,
    "limit": 1,
    "name": "value",
    "query_type": "value",
    "region_id": "value",
    "service_id": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "models": [
    {
      "attrs": [
        {
          "displayName": {
            "en_US": "Name",
            "zh_CN": "Name"
          },
          "enumInfo": [],
          "is_display": false,
          "jsonPath": "$.name",
          "length": 128,
          "name": "name",
          "type": "string"
        },
        {
          "displayName": {
            "en_US": "authType",
            "zh_CN": "认证类型"
          },
          "enumInfo": [
            {
              "en_US": "IAM",
              "value": "IAM",
              "zh_CN": "IAM认证"
            },
            {
              "en_US": "NONE",
              "value": "NONE",
              "zh_CN": "不认证"
            }
          ],
          "is_display": false,
          "jsonPath": "$.properties.authType",
          "length": 128,
          "name": "auth_type",
          "type": "enum"
        }
      ],
      "category": "ServiceStage",
      "console_endpoint_id": "servicestage",
      "description": {
        "en_US": "ServiceStage",
        "zh_CN": "应用管理与运维平台"
      },
      "dimension": [
        "engine_id"
      ],
      "displayName": {
        "en_US": "ServiceStage",
        "zh_CN": "应用管理与运维平台"
      },
      "endpoint_id": "servicestage",
      "id": "ad77fc48-ed9e-4979-bb90-26d4ce062806",
      "name": "CLOUD_CSE_ENGINES",
      "name_space": "SVC.CSE",
      "regionId": "global",
      "region_endpoint_id": "servicestage",
      "rmUrl": "/providers/servicestage/v1/domains/1/regions/{region_id}/cseEngines?nextToken={page_next}\u0026limit={page_limit}",
      "serviceId": "servicestage",
      "showModel": false,
      "supportPerformance": false
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
