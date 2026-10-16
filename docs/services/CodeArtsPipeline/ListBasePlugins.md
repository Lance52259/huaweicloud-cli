# ListBasePlugins

查询基础插件列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v1/{{domain_id}}/relation/plugin/single`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --attribution
    required    string    query    插件属性,可选official、published
  --limit
    required    string    query    大小
  --offset
    required    string    query    偏移
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListBasePlugins --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListBasePlugins --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "attribution": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListBasePlugins --cli-profile=profileName --cli-jsonInput=request.json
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
      "description": "用于执行用户Shell命令",
      "display_name": "执行Shell",
      "icon_url": "",
      "manifest_version": "3",
      "name": "official_shell_plugin",
      "plugin_attribution": "official",
      "publisher_id": null
    },
    {
      "description": "这里的描述是非常长的这里的描述是非常长的这里的描述是非常长的",
      "display_name": "测试新版插件流程2307251",
      "icon_url": "/api/v1/*/common/get-plugin-icon?object_key=test_plugin_230725-b7b10ddbbae14356ab16d649a43d7776-20210811-153521(WeLinkPC).png-ce8df55870164338a72d7e828a966a2a\u0026icon_type=plugin",
      "manifest_version": "3",
      "name": "test_plugin_230725",
      "plugin_attribution": "official",
      "publisher_id": null
    },
    {
      "description": "下载流水线源中配置的代码库。",
      "display_name": "official_git_clone",
      "icon_url": "",
      "manifest_version": null,
      "name": "official_git_clone",
      "plugin_attribution": "official",
      "publisher_id": null
    }
  ],
  "limit": 10,
  "offset": 0,
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
