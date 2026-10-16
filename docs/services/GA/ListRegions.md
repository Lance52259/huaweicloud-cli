# ListRegions

查询区域列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/regions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud GA ListRegions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "regions": [
    {
      "area": "OUTOFCM",
      "region_id": "ap-southeast-1",
      "supported_endpoint_types": [
        "EIP"
      ]
    }
  ],
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
