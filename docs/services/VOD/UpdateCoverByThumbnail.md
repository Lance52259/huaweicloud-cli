# UpdateCoverByThumbnail

将视频截图生成的某张图片设置成封面。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/asset/cover`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --thumbnailUrl
    required    string    body    截图文件的URL。
    
    需要根据媒资ID调用[查询媒资详细信息](https://support.huaweicloud.com/api-vod/vod_04_0202.html)接口获取媒资的截图文件URL。
```

## 请求示例

```bash
hcloud VOD UpdateCoverByThumbnail --cli-profile=profileName --project_id=value --thumbnailUrl=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10062",
  "error_msg": "Media asset or resource does not exist, please check."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
