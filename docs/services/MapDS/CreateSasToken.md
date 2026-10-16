# CreateSasToken

创建SAS token凭据，用于访问瓦片。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`POST /v1/map/sastoken`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --expiry
    required    string    body    令牌到期UTC时间，格式如：2019-04-21T00:44:24Z
    
     日期符合以下格式： yyyy-MM-ddTHH:mm:ssZ 由 ISO 8601 标准指定。
    
    最小值不小于15min，最大值不超过24h
  --keytype
    required    string    body    用于为用户生成令牌的密钥
    
    取值为primary或者secondary
    
    每个用户只有2个apikey，primary的原则就是对比apiKey时间最早的那个。
    
    如果只有一个apikey，primary和secondary都指同一个apiKey
```

## 请求示例

```bash
hcloud MapDS CreateSasToken --cli-profile=profileName --expiry=value --keytype=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  client_id
    string    API key的client_id
  expiry
    string    超期时间，UTC格式
  signature
    string    签名字符串
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "client_id": "ecfb52c6e2fc43d391a9ea9ab1e60d61",
  "expiry": "2022-07-20T12:12:12Z",
  "signature": "tXyTn9LBnQzuI4FOAHgPDFdW28G34ZFSwCzEv72ZXnE%3D"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
