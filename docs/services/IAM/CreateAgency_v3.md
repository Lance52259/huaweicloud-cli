# CreateAgency

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)创建委托。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3.0/OS-AGENCY/agencies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency.domain_id
    required    string    body    委托方账号ID。
  --agency.name
    required    string    body    委托名，长度不大于64位。
  --agency.description
    optional    string    body    委托描述信息，长度不大于255位。
  --agency.duration
    optional    object    body    description: 委托的期限，单位为“天”。默认为FOREVER。取值为“FOREVER"表示委托的期限为永久，取值为"ONEDAY"表示委托的期限为一天,取值为自定义天数表示委托的期限为有限天数，如20。四个参数至少填写一个。
  --agency.trust_domain_id
    optional    string    body    被委托方账号ID。trust_domain_id和trust_domain_name至少填写一个，若都填写优先校验trust_domain_name。
  --agency.trust_domain_name
    optional    string    body    被委托方账号名。trust_domain_id和trust_domain_name至少填写一个，若都填写优先校验trust_domain_name。
```

## 请求示例

1. 执行 `hcloud IAM CreateAgency/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM CreateAgency/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency": {
      "description": "value",
      "domain_id": "value",
      "duration": "value",
      "name": "value",
      "trust_domain_id": "value",
      "trust_domain_name": "value"
    }
  }
}
```

```bash
hcloud IAM CreateAgency/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  agency.create_time
    string    委托创建时间。
  agency.description
    string    委托描述信息。
  agency.domain_id
    string    委托方账号ID。
  agency.duration
    string    委托的期限。取值为"FOREVER"或“null”表示委托的期限为永久，取值为24表示委托的期限为一天，或为24小时。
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

### 成功响应示例（HTTP 201）

```json
{
  "agency": {
    "create_time": "2020-01-20T12:59:20.811642",
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "duration": "FOREVER",
    "expire_time": null,
    "id": "078ade0fc20010004f8fc0034fad529d",
    "name": "IAMAgency",
    "trust_domain_id": "a2cd82a33fb043dc9304bf72a0f38f00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
