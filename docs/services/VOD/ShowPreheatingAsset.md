# ShowPreheatingAsset

查询预热结果。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/asset/preheating`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --task_id
    required    string    query    任务ID
```

## 请求示例

```bash
hcloud VOD ShowPreheatingAsset --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  preheating_results.[N].url
    string    媒资URL。
  preheating_results.[N].status
    string    预热任务状态。
    
    取值如下：
    - processing：处理中
    - succeed：预热完成
    - failed：预热失败
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "preheating_results": [
    {
      "status": "processing",
      "url": "https://example.com/asset/9db42f5e08c15edecd99a98da241994a/313bfd52a75f95ff48e8bf02eca2ab20.flv"
    },
    {
      "status": "succeed",
      "url": "https://example.com/asset/9e455adb02295aa123809e8dc7ca51c1/68b1241af3bf58bcde9914626e07f5af.mp4"
    },
    {
      "status": "failed",
      "url": "https://example.com/asset/9e455adb02295aa123809e8dc7ca51c1/play_video/68b1241af3bf58bcde9914626e07f5af_H.264_480X270_HEAACV1_300.mp4"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
