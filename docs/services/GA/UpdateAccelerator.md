# UpdateAccelerator

更新全球加速器。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`PUT /v1/accelerators/{{accelerator_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --accelerator_id
    required    string    path    全球加速器ID。
  --accelerator.description
    optional    string    body    全球加速器描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  --accelerator.name
    optional    string    body    全球加速器名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
```

## 请求示例

```bash
hcloud GA UpdateAccelerator --cli-profile=profileName --accelerator_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accelerator": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "accelerator description new",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "flavor_id": "00000000-0000-0000-0000-000000000000",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "ip_sets": [
      {
        "area": "OUTOFCM",
        "ip_address": "208.188.100.1",
        "ip_type": "IPV4"
      }
    ],
    "name": "acceleratorNameNew",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "tagKey",
        "value": "tagValue"
      }
    ],
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
