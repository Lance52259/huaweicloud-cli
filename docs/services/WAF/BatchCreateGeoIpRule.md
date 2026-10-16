# BatchCreateGeoIpRule

选中多个策略为这些策略批量添加地理位置访问控制规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/rule/geoip`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    **默认取值：**
    0
  --geoip
    required    string    body    地理位置封禁区域，可通过ShowPolicyGeoipMap接口查询支持的区域
  --policy_ids.[N]
    required    array<string>    body    需要添加规则的策略id
  --white
    required    integer    body    防护动作：
     - 0 拦截
     - 1 放行
     - 2 仅记录
  --description
    optional    string    body    规则描述
  --ip_type
    optional    string    body    ip范围。若您的网站使用独享模式，请确认独享引擎是否全部升级到最新版本，避免造成异常。202412之后的版本支持配置IP范围
  --name
    optional    string    body    地理位置控制规则名称
```

## 请求示例

1. 执行 `hcloud WAF BatchCreateGeoIpRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchCreateGeoIpRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "geoip": "value",
    "ip_type": "value",
    "name": "value",
    "policy_ids": [
      {}
    ],
    "white": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF BatchCreateGeoIpRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则id
  name
    string    地理位置控制规则名称
  policyid
    string    策略id
  geoip
    string    地理位置封禁区域
  white
    integer    防护动作：
     - 0 拦截
     - 1 放行
     - 2 仅记录
  status
    integer    **参数解释：**
    规则状态标识，用于指定规则的启用或关闭状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：关闭
     - 1：开启
    **默认取值：**
    不涉及
  ip_type
    string    ip范围。若您的网站使用独享模式，请确认独享引擎是否全部升级到最新版本，避免造成异常。202412之后的版本支持配置IP范围
  description
    string    规则描述
  timestamp
    integer    创建规则时间戳
  geoTagList.[N]
    array<string>    地理位置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "",
  "geoip": "BJ|SH|TJ|Afghanistan",
  "ip_type": "v4",
  "name": "aaa",
  "white": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
