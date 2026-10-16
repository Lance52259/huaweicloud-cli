# CreateAclStrategyV2

增加一个ACL策略，策略类型通过字段acl_type来确定（permit或者deny），限制的对象的类型可以为IP[或者DOMAIN，这里的DOMAIN对应的acl_value的值为租户名称，而非“www.exampleDomain.com"之类的网络域名。](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/acls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --acl_name
    required    string    body    ACL策略名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3 ~ 64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --acl_type
    required    string    body    类型
    -  PERMIT (白名单类型)
    -  DENY (黑名单类型)
  --acl_value
    required    string    body    ACL策略值，支持一个或多个值，使用英文半角逗号分隔
  --entity_type
    required    string    body    对象类型：
    - IP
    - DOMAIN
    [Site自治版不支持DOMAIN类型。](tag:Site)
```

## 请求示例

1. 执行 `hcloud ROMA CreateAclStrategyV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateAclStrategyV2 --skeleton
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
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA CreateAclStrategyV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  acl_name
    string    名称
  acl_type
    string    类型:
    - PERMIT（白名单类型）
    - DENY（黑名单类型）
  acl_value
    string    ACL策略值
  entity_type
    string    对象类型：
    - IP
    - DOMAIN
    [Site自治版不支持DOMAIN类型。](tag:Site)
  id
    string    编号
  update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "acl_name": "acl_demo",
  "acl_type": "PERMIT",
  "acl_value": "192.168.1.5,192.168.10.1",
  "entity_type": "IP",
  "id": "7eb619ecf2a24943b099833cd24a01ba",
  "update_time": "2020-08-04T08:42:43.461276217Z"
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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620e"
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
