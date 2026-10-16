# ListGcbResourceTags

查询账户全域互联带宽资源的标签

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/gcb/{{resource_id}}/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_id
    required    string    path    资源唯一标识符。
```

## 请求示例

```bash
hcloud CC ListGcbResourceTags/v3 --cli-profile=profileName --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "d6bf8eeb1f2b6e503e88f3dc3024c7e7",
  "tags": [
    {
      "key": "DEV",
      "value": "DEV1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
