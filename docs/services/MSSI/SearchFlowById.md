# SearchFlowById

查询特定flow

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/flows/{{flow_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flow_id
    required    string    path    flow_id
  --version
    optional    string    query    流版本
```

## 请求示例

```bash
hcloud MSSI SearchFlowById --cli-profile=profileName --project_id=value --flow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apic_id
    string    发布到apic的api id
  apic_release_status
    string    发布到apic的状态
  apig_url
    string    api流注册到apig的url
  connectors.[N]
    array<object>    连接器
  connectors_latest.[N]
    array<object>    连接器最新版本
  creatd_time
    string    创建时间
  description
    string    流的描述信息
  dev_status
    string    开发状态
  domain_id
    string    租户ID
  enterprise_project_id
    string    企业项目id
  enterprise_project_name
    string    企业项目名称
  extend_configs
    object    流/流模板扩展配置列表
  flow_source_type
    string    流来源： inner: 公共流模板； custom： 我的流模板
  functions
    object    流/流模板函数列表
  graph
    object    流的编排数据(大josn)
  his_transfer_status
    string    -
  icon
    string    logo base64编码
  id
    string    ID
  installed_connector
    string    已部署的connector id
  is_valid
    boolean    -
  label
    string    -
  name
    string    流的名称
  notice_status
    string    -
  project_id
    string    用户项目ID
  schemaVersion
    string    schema版本
  status
    string    流的状态
  steps.[N].{*}
    object    -
  tags.[N].tagKey
    string    标签key
  tags.[N].tagValue
    string    标签value
  template_id
    string    模板ID
  template_name
    string    模板名称
  test_result
    string    测试结果
  type
    string    类型
  updated_time
    string    修改时间
  user_id
    string    账号（所有者）
  version
    string    流的版本号
  webhook
    string    webhook触发url的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apic_id": "297e5dcc7c885182017c885186e20012",
  "apic_release_status": "released",
  "apig_url": "URL",
  "connectors": "connectors in json",
  "connectors_latest": "connectors in json",
  "creatd_time": "string",
  "description": "每天通过电子邮件给我发送天气预报",
  "dev_status": "草稿",
  "domain_id": "domainId001",
  "enterprise_project_id": "string",
  "enterprise_project_name": "string",
  "extend_configs": {},
  "flow_source_type": "string",
  "functions": {},
  "graph": "flowGraph in json",
  "his_transfer_status": "string",
  "icon": "theme/default/images/embed-connector/default.svg",
  "id": "297e5dcc7c885182017c885186e20000",
  "installed_connector": "297e5dcc7c885182017c885186222000,297e5dcc7c885182333c885186e20000",
  "is_valid": false,
  "label": "string",
  "name": "每天给我发送天气预报",
  "notice_status": "string",
  "project_id": "projectId001",
  "schemaVersion": "1.0",
  "status": "URL",
  "steps": "steps in json",
  "tags": "[]",
  "template_id": "297e5dcc7c885182017c885186e20012",
  "template_name": "模板名称",
  "test_result": "success",
  "type": "api流",
  "updated_time": "string",
  "user_id": "userId001",
  "version": "1.0",
  "webhook": "URL"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "500",
  "error_msg": "failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
