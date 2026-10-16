# CreateApplicationGroup

创建分组。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud COC CreateApplicationGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateApplicationGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application_id": "value",
    "component_id": "value",
    "name": "value",
    "region_id": "value",
    "related_domain_id": "value",
    "relation_configurations": [
      {
        "parameters": {
          "{*}": "value"
        },
        "type": "value"
      }
    ],
    "sync_mode": "value",
    "sync_rules": [
      {
        "ep_id": "value",
        "rule_tags": "value"
      }
    ],
    "vendor": "value"
  }
}
```

```bash
hcloud COC CreateApplicationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
