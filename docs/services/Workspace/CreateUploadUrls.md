# CreateUploadUrls

生成OBS预签名上传地址，用于企业自研技能包上传。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skill-packages/upload-urls`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateUploadUrls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateUploadUrls --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "package_name": "internal-doc-helper.tar.gz",
    "regions": [
      {}
    ],
    "slug": "internal-doc-helper",
    "version": "1.0.0"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateUploadUrls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
