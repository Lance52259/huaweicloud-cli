# ListEndpointsDetails

查询扩展点列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v1/serviceconnection/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_uuid
    required    string    query    项目uuid
  --region_name
    required    string    query    区域名
  --limit
    optional    integer    query    每页显示数
  --module_id
    optional    string    query    模块id
  --offset
    optional    integer    query    页码
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListEndpointsDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListEndpointsDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "module_id": "value",
    "offset": 1,
    "project_uuid": "value",
    "region_name": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListEndpointsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "endpoints": [
      {
        "created_by": {
          "user_id": "user_id",
          "username": "user_01"
        },
        "data": {
          "key1": "value1",
          "key2": "value2"
        },
        "name": "test",
        "project_uuid": "6cb920b7932948a3ade7ec1d712494eb",
        "region_name": "regionName",
        "url": "https://test.com",
        "uuid": "c6bbed0feaea4c6aa24da7fd86b886e8"
      }
    ]
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
