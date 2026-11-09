# UpdateFlow

更新flow

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/flows/{{flow_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flow_id
    required    string    path    flow_id
  --apic_id
    optional    string    body    发布到apic的api id
  --apic_release_status
    optional    string    body    发布到apic的状态
  --apig_url
    optional    string    body    api流注册到apig的url
  --connectors.[N]
    optional    array<object>    body    连接器
  --connectors_latest.[N]
    optional    array<object>    body    连接器最新版本
  --creatd_time
    optional    string    body    创建时间
  --description
    optional    string    body    流的描述信息
  --dev_status
    optional    string    body    开发状态
  --domain_id
    optional    string    body    租户ID
  --enterprise_project_id
    optional    string    body    企业项目id
  --enterprise_project_name
    optional    string    body    企业项目名称
  --extend_configs
    optional    object    body    流/流模板扩展配置列表
  --flow_source_type
    optional    string    body    流来源： inner: 公共流模板； custom： 我的流模板
  --functions
    optional    object    body    流/流模板函数列表
  --graph
    optional    object    body    流的编排数据(大josn)
  --his_transfer_status
    optional    string    body    -
  --icon
    optional    string    body    logo base64编码
  --id
    optional    string    body    ID
  --installed_connector
    optional    string    body    已部署的connector id
  --is_valid
    optional    boolean    body    -
  --label
    optional    string    body    -
  --name
    optional    string    body    流的名称
  --notice_status
    optional    string    body    -
  --project_id
    optional    string    body    用户项目ID
  --schemaVersion
    optional    string    body    schema版本
  --status
    optional    string    body    流的状态
  --steps.[N].{*}
    optional    object    body    -
  --tags.[N].tagKey
    optional    string    body    标签key
  --tags.[N].tagValue
    optional    string    body    标签value
  --template_id
    optional    string    body    模板ID
  --template_name
    optional    string    body    模板名称
  --test_result
    optional    string    body    测试结果
  --type
    optional    string    body    类型
  --updated_time
    optional    string    body    修改时间
  --user_id
    optional    string    body    账号（所有者）
  --version
    optional    string    body    流的版本号
  --webhook
    optional    string    body    webhook触发url的ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MSSI UpdateFlow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSSI UpdateFlow --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apic_id": "297e5dcc7c885182017c885186e20012",
    "apic_release_status": "released",
    "apig_url": "URL",
    "connectors": [
      {}
    ],
    "connectors_latest": [
      {}
    ],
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
    "steps": [
      {
        "{*}": "value"
      }
    ],
    "tags": [
      {
        "tagKey": "string",
        "tagValue": "string"
      }
    ],
    "template_id": "297e5dcc7c885182017c885186e20012",
    "template_name": "模板名称",
    "test_result": "success",
    "type": "api流",
    "updated_time": "string",
    "user_id": "userId001",
    "version": "1.0",
    "webhook": "URL"
  },
  "path": {
    "flow_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MSSI UpdateFlow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apig_url
    string    api流注册到apig的url
  flow_id
    string    ID
  steps.[N]
    array<object>    函数连接器对应functionId
  webhook
    string    webhook触发url的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apig_url": "URL",
  "flow_id": "297e5dcc7c885182017c885186e20000",
  "steps": "URL",
  "webhook": "URL"
}
```
### 成功响应示例（HTTP 201）

```json
{
  "apig_url": "URL",
  "flow_id": "297e5dcc7c885182017c885186e20000",
  "steps": "URL",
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
