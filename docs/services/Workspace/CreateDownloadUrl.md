# CreateDownloadUrl

生成企业自研技能包的OBS预签名下载地址。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skills/{{skill_id}}/packages/{{package_id}}/download-url`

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
  --package_id
    required    string    path    技能包标识。
  --skill_id
    required    string    path    技能标识。
  --region
    required    string    body    指定下载 region。
```

## 请求示例

1. 执行 `hcloud Workspace CreateDownloadUrl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateDownloadUrl --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "region": "value"
  },
  "path": {
    "package_id": "value",
    "skill_id": "value"
  }
}
```

```bash
hcloud Workspace CreateDownloadUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  download_url
    string    OBS 预签名下载地址。
  obs_bucket
    string    OBS 桶名。
  obs_object_key
    string    OBS 对象键。
  expires_at
    string    下载地址过期时间（ISO8601格式，UTC时区）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "download_url": "https://wks-skills-cn-north-7.obs.cn-north-7.myhuaweicloud.com/skills/internal-doc-helper/1.0.0/internal-doc-helper-1.0.0.zip?X-Amz-Algorithm=AWS4-HMAC-SHA256\u0026X-Amz-Date=20260601T103000Z\u0026X-Amz-Expires=3600\u0026...",
  "expires_at": "2026-06-01T11:30:00Z",
  "obs_bucket": "wks-skills-cn-north-7",
  "obs_object_key": "skills/internal-doc-helper/1.0.0/internal-doc-helper-1.0.0.zip"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
