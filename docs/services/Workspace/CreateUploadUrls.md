# CreateUploadUrls

生成OBS预签名上传地址，用于企业自研技能包上传。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skill-packages/upload-urls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Client-Token
    optional    string    header    幂等性标识，UUID格式。
    创建类接口携带该请求头，服务端据此实现幂等控制；响应头返回相同值。
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --package_name
    required    string    body    包文件名。
  --regions.[N]
    required    array<string>    body    目标 region 列表。
  --slug
    required    string    body    技能slug（用于构建 OBS 路径）。
  --version
    required    string    body    版本号（用于构建 OBS 路径）。
```

## 请求示例

1. 执行 `hcloud Workspace CreateUploadUrls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateUploadUrls --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "package_name": "value",
    "regions": [
      {}
    ],
    "slug": "value",
    "version": "value"
  }
}
```

```bash
hcloud Workspace CreateUploadUrls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  upload_urls.[N].region
    string    区域标识。
  upload_urls.[N].upload_url
    string    OBS 预签名上传地址。
  upload_urls.[N].obs_bucket
    string    OBS 桶名。
  upload_urls.[N].obs_object_key
    string    OBS 对象键。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "upload_urls": [
    {
      "obs_bucket": "wks-skills-cn-north-7",
      "obs_object_key": "skills/internal-doc-helper/1.0.0/internal-doc-helper.tar.gz",
      "region": "cn-north-7",
      "upload_url": "https://wks-skills-cn-north-7.obs.cn-north-7.myhuaweicloud.com/skills/internal-doc-helper/1.0.0/internal-doc-helper.tar.gz?X-Amz-Algorithm=AWS4-HMAC-SHA256\u0026X-Amz-Date=20260601T000000Z\u0026X-Amz-Expires=3600\u0026..."
    },
    {
      "obs_bucket": "wks-skills-cn-south-1",
      "obs_object_key": "skills/internal-doc-helper/1.0.0/internal-doc-helper.tar.gz",
      "region": "cn-south-1",
      "upload_url": "https://wks-skills-cn-south-1.obs.cn-south-1.myhuaweicloud.com/skills/internal-doc-helper/1.0.0/internal-doc-helper.tar.gz?X-Amz-Algorithm=AWS4-HMAC-SHA256\u0026X-Amz-Date=20260601T000000Z\u0026X-Amz-Expires=3600\u0026..."
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
