# AssociateSignatureKey

签名密钥创建后，需要绑定到API才能生效。将签名密钥绑定到API后，则API网关请求后端服务时就会使用这个签名密钥进行加密签名，后端服务可以校验这个签名来验证请求来源。 将指定的签名密钥绑定到一个或多个已发布的API上。 同一个API发布到不同的环境可以绑定不同的签名密钥；一个API在发布到特定环境后只能绑定一个签名密钥。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`POST /v1.0/apigw/sign-bindings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --publish_ids.[N]
    required    array<string>    body    API的发布记录编号
  --sign_id
    required    string    body    签名密钥编号
```

## 请求示例

1. 执行 `hcloud APIG AssociateSignatureKey/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG AssociateSignatureKey/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "publish_ids": [
      {}
    ],
    "sign_id": "value"
  }
}
```

```bash
hcloud APIG AssociateSignatureKey/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  bindings.[N].publish_id
    string    API的发布编号
  bindings.[N].api_id
    string    API编号
  bindings.[N].sign_secret
    string    签名密钥的密钥
  bindings.[N].group_name
    string    API所属分组的名称
  bindings.[N].sign_id
    string    签名密钥的编号
  bindings.[N].sign_key
    string    签名密钥的key
  bindings.[N].binding_time
    string    绑定时间
  bindings.[N].env_id
    string    API所属环境的编号
  bindings.[N].env_name
    string    API所属环境的名称
  bindings.[N].sign_name
    string    签名密钥的名称
  bindings.[N].api_type
    integer    API类型
  bindings.[N].api_name
    string    API名称
  bindings.[N].id
    string    绑定关系的ID
  bindings.[N].api_remark
    string    API描述
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "bindings": [
    {
      "api_id": "3c6769c6-ec61-4b45-b478-c60310dbaa1b",
      "api_name": "bbb",
      "api_remark": "",
      "api_type": 1,
      "binding_time": "2018-02-07T03:17:26.396039456Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "group_name": "asd",
      "id": "d8426fb090e442c4a56a35e451bea085",
      "sign_id": "3a793b65a9034bdfae08924f149bfb4a",
      "sign_key": "abcd_123456789",
      "sign_name": "signature01",
      "sign_secret": "sig******ret"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
