# UploadBasicPlugin

上传基础插件

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v3/{{domain_id}}/extension/upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --business_type
    required    string    query    业务类型
  --plugin_name
    required    string    query    插件名
  --upload_file
    required    file    formData    -
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline UploadBasicPlugin --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline UploadBasicPlugin --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "upload_file": "path/to/file"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "business_type": "value",
    "plugin_name": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline UploadBasicPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
true
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
