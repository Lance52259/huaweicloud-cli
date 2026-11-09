# CreateUserDisclaimer

创建租户签署免责条款

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/geip/user-disclaimer-records`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
```

## 请求示例

```bash
hcloud GEIP CreateUserDisclaimer --cli-profile=profileName --X-Apig-AppCode=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    本次请求的编号
  user_disclaimer_record
    string    免责条款对象
  user_disclaimer_record.domain_id
    string    - 租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  user_disclaimer_record.created_at
    string    创建时间
  user_disclaimer_record.updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "b87e849d1b10a414d57b12bf427f8570",
  "user_disclaimer_record": {
    "created_at": "2023-06-05T09:37:19Z",
    "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
    "updated_at": "2023-06-05T09:37:19Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
