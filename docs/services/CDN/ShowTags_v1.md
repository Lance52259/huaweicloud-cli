# ShowTags

用于查询资源标签列表。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/configuration/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_id
    required    string    query    资源id。
     > 域名ID
```

## 请求示例

```bash
hcloud CDN ShowTags/v1 --cli-profile=profileName --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签键。长度1~128个字符, 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
  tags.[N].value
    string    标签值。长度0~255个字符,  可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
