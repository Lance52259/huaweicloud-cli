# ListSupportResourceTypes

查询计量支持的资源类型。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/resource-types`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --region_id
    required    string    query    地域ID。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值范围：1-1000。未传该参数时，默认返回1000条数据。
  --start
    optional    integer    query    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListSupportResourceTypes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListSupportResourceTypes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "region_id": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListSupportResourceTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_types": [
    {
      "cloud_service_type_code": "",
      "region_id": "cn-global-137",
      "resource_type_code": "hws.resource.type.natgateway",
      "resource_type_name": "NAT Gateway",
      "service_id": "vpc"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
