# UpdateAclStrategyV2

修改指定的ACL策略，其中可修改的属性为：acl_name、acl_type、acl_value，其它属性不可修改。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/acls/{{acl_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --acl_id
    required    string    path    ACL策略的编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --acl_name
    required    string    body    ACL策略名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3 ~ 64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --acl_type
    required    string    body    类型。
    - PERMIT：白名单类型
    - DENY：黑名单类型
  --acl_value
    required    string    body    ACL策略值，支持一个或多个值，使用英文半角逗号分隔。
    - entity_type为IP时，策略值需填写IP地址，最多可支持100个IP地址。
    - entity_type为DOMAIN时，策略值需填写账号名，账号支持除英文半角逗号以外的任意ASCII字符，账号名长度限制在1-64个字符，不支持纯数字。多账号名字符的总长度不超过1024。
    - entity_type为DOMAIN_ID时，策略值需填写账号ID，获取方式请参见API参考的“附录 > 获取账号ID”章节。
  --entity_type
    required    string    body    对象类型：
    - IP：IP地址
    - DOMAIN：账号名
    - DOMAIN_ID：账号ID
```

## 请求示例

1. 执行 `hcloud APIG UpdateAclStrategyV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateAclStrategyV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "acl_name": "value",
    "acl_type": "value",
    "acl_value": "value",
    "entity_type": "value"
  },
  "path": {
    "acl_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG UpdateAclStrategyV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  acl_name
    string    名称
  acl_type
    string    类型。
    - PERMIT：白名单类型
    - DENY：黑名单类型
  acl_value
    string    ACL策略值
  entity_type
    string    对象类型：
    - IP
    - DOMAIN
    - DOMAIN_ID
  id
    string    编号
  update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "acl_name": "acl_demo",
  "acl_type": "PERMIT",
  "acl_value": "192.168.1.5,192.168.10.1",
  "entity_type": "IP",
  "id": "7eb619ecf2a24943b099833cd24a01ba",
  "update_time": "2020-08-04T08:54:55.975856802Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:acl_type. Please refer to the support documentation"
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3006",
  "error_msg": "Access control policy 7eb619ecf2a24943b099833cd24a01ba does not exist"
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
