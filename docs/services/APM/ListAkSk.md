# ListAkSk

获取该用户创建的ak/sk列表。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/systemmng/get-ak-sk-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud APM ListAkSk --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_ak_sk_models.[N].id
    integer    ak/sk的id。
  access_ak_sk_models.[N].gmt_create
    string    ak/sk的生成时间。
  access_ak_sk_models.[N].gmt_modify
    string    ak/sk的修改时间。
  access_ak_sk_models.[N].inner_domain_id
    integer    内部租户id。
  access_ak_sk_models.[N].ak
    string    生成的ak。
  access_ak_sk_models.[N].sk
    string    生成的sk。
  access_ak_sk_models.[N].status
    string    ak/sk的状态。
  access_ak_sk_models.[N].descp
    string    ak/sk的描述信息。
  access_ak_sk_models.[N].gmt_create_timestamp
    integer    ak/sk的生成时间戳。
  access_ak_sk_models.[N].gmt_modify_timestamp
    integer    ak/sk的修改时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_ak_sk_models": [
    {
      "ak": "vca******04j",
      "descp": "auto create",
      "gmt_create": "1654585924000",
      "gmt_modify": "1654575214000",
      "id": 1,
      "inner_domain_id": 1,
      "sk": "ktns******6iq6t9m",
      "status": "enable"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
