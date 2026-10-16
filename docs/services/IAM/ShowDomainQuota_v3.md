# ShowDomainQuota

该接口可以用于查询账号配额。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-QUOTA/domains/{{domain_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    待查询的账号ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --type
    optional    string    query    查询配额的类型，取值范围为：user, group, idp, agency, policy, assigment_group_mp, assigment_agency_mp, assigment_group_ep, assigment_user_ep, mapping。
```

## 请求示例

```bash
hcloud IAM ShowDomainQuota/v3 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].max
    integer    配额最大值。
  quotas.resources.[N].min
    integer    配额最小值。
  quotas.resources.[N].quota
    integer    当前配额。
  quotas.resources.[N].type
    string    配额类型。
  quotas.resources.[N].used
    integer    已使用的配额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1000,
        "min": 50,
        "quota": 50,
        "type": "user",
        "used": 10
      },
      {
        "max": 300,
        "min": 10,
        "quota": 20,
        "type": "group",
        "used": 8
      },
      {
        "max": 20,
        "min": 10,
        "quota": 10,
        "type": "idp",
        "used": 9
      },
      {
        "max": 300,
        "min": 10,
        "quota": 50,
        "type": "agency",
        "used": 12
      },
      {
        "max": 300,
        "min": 128,
        "quota": 200,
        "type": "policy",
        "used": 8
      },
      {
        "max": 500,
        "min": 50,
        "quota": 200,
        "type": "assigment_group_mp",
        "used": 8
      },
      {
        "max": 500,
        "min": 50,
        "quota": 200,
        "type": "assigment_agency_mp",
        "used": 8
      },
      {
        "max": 5000,
        "min": 50,
        "quota": 500,
        "type": "assigment_group_ep",
        "used": 8
      },
      {
        "max": 5000,
        "min": 50,
        "quota": 500,
        "type": "assigment_user_ep",
        "used": 8
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IAM.0007",
  "error_msg": "Request parameter %(key)s is invalid."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
