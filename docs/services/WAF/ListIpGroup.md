# ListIpGroup

查询地址组列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/ip-groups`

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
  --ip
    optional    string    query    单个ip地址或ip段，传入该参数将查询包含传入的ip地址或ip段的地址组
  --name
    optional    string    query    ip地址组名称，支持模糊查询
  --page
    optional    integer    query    页码，默认值为1
  --pagesize
    optional    integer    query    每页的条数，单页条数限制100，默认值为10
```

## 请求示例

1. 执行 `hcloud WAF ListIpGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListIpGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "ip": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

```bash
hcloud WAF ListIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    该用户当前企业项目下Ip地址组数量，只包含本地地址组
  items.[N].id
    string    地址组id
  items.[N].name
    string    地址组名称
  items.[N].ips
    string    地址组ip（以逗号分隔的ip或ip段）
  items.[N].ip_remarks.{*}
    string    ip或ip段的备注
  items.[N].size
    integer    地址组长度
  items.[N].rules.[N].rule_id
    string    规则id
  items.[N].rules.[N].rule_name
    string    规则名称
  items.[N].rules.[N].policy_id
    string    策略id
  items.[N].rules.[N].policy_name
    string    策略名称
  items.[N].share_info.share_count
    integer    共享用户数
  items.[N].share_info.accept_count
    integer    接受用户数
  items.[N].share_info.process_status
    integer    处理状态
  items.[N].description
    string    地址组描述
  cloud_total
    integer    该用户总的Ip地址组数量，包含本地与共享地址组
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "description": "",
      "id": "c36e896b18ee486a81026fce8e69fb1a",
      "ip_remarks": {
        "1.1.1.1": "demo"
      },
      "ips": "1.1.1.1",
      "name": "sfddf",
      "rules": [],
      "share_info": {
        "accept_count": 0,
        "process_status": 0,
        "share_count": 0
      }
    }
  ],
  "total": 1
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
