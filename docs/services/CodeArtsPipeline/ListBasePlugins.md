# ListBasePlugins

查询基础插件列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v1/{{domain_id}}/relation/plugin/single`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline ListBasePlugins --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListBasePlugins --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline ListBasePlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
