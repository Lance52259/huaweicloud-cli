# ShowInternetBandwidthTags

查询全域公网带宽标签

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/internet-bandwidth/{{resource_id}}/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --resource_id
    required    string    path    -
```

## 请求示例

```bash
hcloud GEIP ShowInternetBandwidthTags --cli-profile=profileName --X-Apig-AppCode=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "44bd22171c30de85dc17c20f6e08c51b",
  "tags": [
    {
      "key": "tag1",
      "value": "tom"
    },
    {
      "key": "tag2",
      "value": "jack"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
