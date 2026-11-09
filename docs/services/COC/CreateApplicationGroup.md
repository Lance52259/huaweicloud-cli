# CreateApplicationGroup

创建分组。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/groups`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --component_id
    required    string    body    组件id。
  --name
    required    string    body    分组名称。
  --region_id
    required    string    body    region id。
  --sync_mode
    required    string    body    资源同步方式，MANUAL表示手动，AUTO表示智能关联。
  --application_id
    optional    string    body    应用id。
  --related_domain_id
    optional    string    body    关联帐号id。
  --relation_configurations.[N].parameters.{*}
    optional    string    body    配置参数。
  --relation_configurations.[N].type
    optional    string    body    配置类型。
  --sync_rules.[N].ep_id
    optional    string    body    企业项目id。
  --sync_rules.[N].rule_tags
    optional    string    body    关联标签。
  --vendor
    optional    string    body    厂商（默认RMS，可填RMS/ALI/OTHER）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC CreateApplicationGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateApplicationGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "application_id": "string",
    "component_id": "id",
    "name": "name",
    "region_id": "region",
    "related_domain_id": "domainId",
    "relation_configurations": [
      {
        "parameters": {
          "{*}": "value"
        },
        "type": "string"
      }
    ],
    "sync_mode": "string",
    "sync_rules": [
      {
        "ep_id": "string",
        "rule_tags": "string"
      }
    ],
    "vendor": "RMS"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CreateApplicationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    CloudCMDB分配的uuid。
  data.name
    string    名称。
  data.vendor
    string    厂商（默认RMS，可填RMS/ALI/OTHER）。
  data.code
    string    分组code。
  data.domain_id
    string    租户id。
  data.region_id
    string    region id。
  data.component_id
    string    组件id。
  data.application_id
    string    应用id。
  data.path
    string    分组路径。
  data.sync_mode
    string    资源关联模式，MANUAL表示手动关联，AUTO表示智能关联。
  data.create_time
    string    创建时间。
  data.update_time
    string    更新时间。
  data.sync_rules.[N].ep_id
    string    企业项目id。
  data.sync_rules.[N].rule_tags
    string    关联标签。
  data.related_domain_id
    string    跨帐号资源所属的domainId。
  data.relation_configurations.[N].type
    string    配置类型。
  data.relation_configurations.[N].parameters.{*}
    string    配置参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "application_id": "string",
      "code": "string",
      "component_id": "string",
      "create_time": "string",
      "domain_id": "string",
      "id": "string",
      "name": "68510b8a61c21e48e03d26fb",
      "path": "string",
      "region_id": "string",
      "related_domain_id": null,
      "relation_configurations": null,
      "sync_mode": "string",
      "sync_rules": "string",
      "update_time": "string",
      "vendor": "RMS"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
