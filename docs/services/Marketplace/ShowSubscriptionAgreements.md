# ShowSubscriptionAgreements

查询下单待签署协议

- 云服务：Marketplace（Marketplace）
- 接口版本：v1
- 请求方式：`POST /api/mkp-openapi-public/global/v1/subscription-agreements-query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --offering_id
    required    string    body    商品id
```

## 请求示例

```bash
hcloud Marketplace ShowSubscriptionAgreements --cli-profile=profileName --offering_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    返回码
  error_msg
    string    返回描述
  data.agreements.[N].agreement_id
    string    协议id
  data.agreements.[N].name
    string    协议名称
  data.agreements.[N].version
    string    协议版本
  data.agreements.[N].url
    string    协议链接
  data.agreements.[N].content
    string    协议内容
  data.agreements.[N].language
    string    语言
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
