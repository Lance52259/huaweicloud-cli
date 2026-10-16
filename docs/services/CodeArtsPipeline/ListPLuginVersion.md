# ListPLuginVersion

查询插件所有版本信息

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v1/{{domain_id}}/agent-plugin/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --limit
    required    string    query    大小
  --offset
    required    string    query    偏移
  --plugin_name
    required    string    query    插件名
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListPLuginVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListPLuginVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "plugin_name": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListPLuginVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "active": 1,
      "business_type": "Normal",
      "business_type_display_name": "通用",
      "create_time": "1699931374000",
      "creator": "devcloud_devcloud_h00485561_01",
      "description": "",
      "display_name": "hhjk",
      "icon_url": "",
      "maintainers": "[\"847a5317086c41798469d0868535943a\"]",
      "manifest_version": "3",
      "op_time": "1699931374000",
      "op_user": "devcloud_devcloud_h00485561_01",
      "plugin_attribution": "custom",
      "plugin_composition_type": "multi",
      "plugin_name": "fff",
      "publisher_unique_id": null,
      "refer_count": null,
      "runtime_attribution": "agent",
      "unique_id": "d4d18039ac4248b68d38aca463a0c35a",
      "usage_count": null,
      "version": "0.0.1",
      "version_attribution": "formal",
      "version_description": "",
      "version_state": "waiting",
      "workspace_id": "ce8df55870164338a72d7e828a966a2a"
    }
  ],
  "limit": 1,
  "offset": 0,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
