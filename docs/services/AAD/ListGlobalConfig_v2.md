# ListGlobalConfig

查询控制台WAF全局配置

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/domains/global-config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AAD ListGlobalConfig/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  support_tls.[N]
    array<string>    支持的tls版本列表
  cipher.[N].name
    string    套件名称
  cipher.[N].algo
    string    对应的加密算法
  cipher.[N].desc_cn
    string    中文描述
  cipher.[N].desc_en
    string    英文描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cipher": [
    {
      "algo": "test_d16d3ac5961b",
      "desc_cn": "test_5e1ba6470029",
      "desc_en": "test_65f45f1a5be1",
      "name": "test_ecb3d94fee3d"
    }
  ],
  "support_tls": [
    "test_bd37ab69b81e"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
