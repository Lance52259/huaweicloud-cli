# UpdateAgency

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改委托。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-AGENCY/agencies/{{agency_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agency_id
    required    string    path    待修改的委托ID，获取方式请参见：[获取委托名、委托ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --agency.description
    optional    string    body    委托描述信息，长度不大于255位。四个参数至少填写一个。
  --agency.duration
    optional    object    body    委托的期限，单位为“天”。默认为FOREVER。取值为“FOREVER"表示委托的期限为永久，取值为"ONEDAY"表示委托的期限为一天,取值为自定义天数表示委托的期限为有限天数，如20。四个参数至少填写一个。
  --agency.trust_domain_id
    optional    string    body    被委托方账号ID。如果trust_domain_id和trust_domain_name都填写，则优先校验trust_domain_name。四个参数至少填写一个。
  --agency.trust_domain_name
    optional    string    body    被委托方账号名。如果trust_domain_id和trust_domain_name都填写，则优先校验trust_domain_name。四个参数至少填写一个。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM UpdateAgency/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateAgency/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency": {
      "description": "IAMDescription",
      "duration": "FOREVER",
      "trust_domain_id": "35d7706cedbc49a18df0783d00269c20",
      "trust_domain_name": "IAMDomainB"
    }
  },
  "path": {
    "agency_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM UpdateAgency/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency.create_time
    string    委托创建时间。
  agency.description
    string    委托描述信息。
  agency.domain_id
    string    委托方账号ID。
  agency.duration
    object    委托的期限。取值为"FOREVER"或“null”表示委托的期限为永久，取值为24表示委托的期限为一天，或为24小时。
  agency.expire_time
    string    委托过期时间。“null”表示不过期。
  agency.id
    string    委托ID。
  agency.name
    string    委托名。
  agency.trust_domain_id
    string    被委托方账号ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency": {
    "create_time": "2020-01-04T03:37:16.000000",
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "duration": "ONEDAY",
    "expire_time": "2020-01-21T13:06:11.241588",
    "id": "0760a9e2a60026664f1fc0031f9f205e",
    "name": "IAMAgency",
    "trust_domain_id": "b2cd82a33fb043dc9304bf72a0f38f00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
