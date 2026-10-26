# ListPLuginVersion

查询插件所有版本信息

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v1/{{domain_id}}/agent-plugin/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline ListPLuginVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListPLuginVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline ListPLuginVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
