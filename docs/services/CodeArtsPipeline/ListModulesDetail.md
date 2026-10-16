# ListModulesDetail

查询插件列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v2/extensions/modules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --locations.[N]
    required    array<string>    query    扩展点
  --limit
    optional    integer    query    每页显示数
  --name
    optional    string    query    名称
  --offset
    optional    integer    query    页码
  --productLine
    optional    string    query    产品线
  --project_uuid
    optional    string    query    项目uuid
  --region_name
    optional    string    query    区域名
  --tags.[N]
    optional    array<string>    query    标签
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListModulesDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListModulesDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "locations.[N]": [
      "value1"
    ],
    "name": "value",
    "offset": 1,
    "productLine": "value",
    "project_uuid": "value",
    "region_name": "value",
    "tags.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CodeArtsPipeline ListModulesDetail --cli-profile=profileName --cli-jsonInput=request.json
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
    "test": {
      "data": [],
      "total": 0
    }
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
