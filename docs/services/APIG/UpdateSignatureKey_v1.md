# UpdateSignatureKey

修改指定签名密钥的详细信息。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`PUT /v1.0/apigw/signs/{{sign_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --sign_id
    required    string    path    签名密钥编号
  --name
    required    string    body    签名密钥的名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3 ~ 64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --sign_key
    required    string    body    签名密钥的key。支持英文，数字，下划线，中划线，且只能以英文字母开头，8 ~ 32字符。未填写时后台自动生成。
  --sign_secret
    required    string    body    签名密钥的密钥。支持英文，数字，下划线，中划线，!，@，#，$，%，且只能以英文字母开头，16 ~ 64字符。未填写时后台自动生成。
```

## 请求示例

1. 执行 `hcloud APIG UpdateSignatureKey/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateSignatureKey/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "sign_key": "value",
    "sign_secret": "value"
  },
  "path": {
    "sign_id": "value"
  }
}
```

```bash
hcloud APIG UpdateSignatureKey/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sign_secret
    string    签名密钥的密钥
  update_time
    string    更新时间
  create_time
    string    创建时间
  name
    string    签名密钥的名称
  id
    string    签名密钥的编号
  sign_key
    string    签名密钥的key
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2018-02-06T12:17:36.039953112Z",
  "id": "3a793b65a9034bdfae08924f149bfb4a",
  "name": "signature01",
  "sign_key": "abcd_123456789123456",
  "sign_secret": "sig******ret",
  "update_time": "2018-02-06T12:17:36.039954198Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
