# ListApiGroupsV2

查询API分组列表。

如果是租户操作，则查询该租户下所有的分组；如果是管理员权限账号操作，则查询的是所有租户的分组。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --id
    optional    string    query    API分组编号
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --name
    optional    string    query    API分组名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，目前仅支持API分组名称
```

## 请求示例

1. 执行 `hcloud APIG ListApiGroupsV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApiGroupsV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

```bash
hcloud APIG ListApiGroupsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  groups.[N]
    array<string>    分组列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "is_default": 2,
      "name": "api_group_001",
      "on_sell_status": 2,
      "register_time": "2020-07-31T06:55:55Z",
      "remark": "API group 1",
      "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
      "sl_domain_access_enabled": true,
      "sl_domains": [
        "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
        "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
      ],
      "status": 1,
      "update_time": "2020-07-31T06:55:55Z",
      "url_domains": [
        {
          "domain": "test.com",
          "id": "e91b83b07744e8eb1872d695ed4743b",
          "is_has_trusted_root_ca": false,
          "ssl_id": "ddsa83b07744e8eb1872d695ed4743b",
          "ssl_infos": [
            {
              "algorithm_type": "RSA",
              "is_has_trusted_root_ca": true,
              "ssl_id": "ddsa83b07744e8eb1872d695ed4743b",
              "ssl_name": "cert_RSA",
              "type": 2
            },
            {
              "algorithm_type": "SM2",
              "is_has_trusted_root_ca": false,
              "ssl_id": "767d93f1b78840bdb9a8e7d46450c64a",
              "ssl_name": "cert_SM2",
              "type": 2
            }
          ],
          "ssl_name": "cert_RSA"
        }
      ]
    },
    {
      "id": "02a8ab3cb2784de5a096852829671ae7",
      "is_default": 2,
      "name": "api_group_002",
      "on_sell_status": 2,
      "register_time": "2020-06-24T15:29:42.421926Z",
      "remark": "API group 2",
      "sl_domain": "02a8ab3cb2784de5a096852829671ae7.apic.****.com",
      "sl_domain_access_enabled": true,
      "sl_domains": [
        "02a8ab3cb2784de5a096852829671ae7.apic.****.com",
        "02a8ab3cb2784de5a096852829671ae7.apic.****.cn"
      ],
      "status": 1,
      "update_time": "2020-06-24T15:29:42.421926Z"
    }
  ],
  "size": 2,
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
