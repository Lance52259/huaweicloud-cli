# CreateAssociatedResourceRules

按照规则和region来批量启用规则

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`POST /v2/tms/associated-resources/rules/batch-create`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --rules.[N].auto_delete_status
    optional    string    body    关系解除后自动删除能力状态：enable、disable
  --rules.[N].existing_resource_status
    optional    string    body    存量资源生效状态：enable、disable
  --rules.[N].region_id
    optional    string    body    规则生效的regionId
  --rules.[N].setting_name
    optional    string    body    规则配置名称
  --rules.[N].tag_keys.[N]
    optional    array<string>    body    标签键列表
```

## 请求示例

1. 执行 `hcloud TMS CreateAssociatedResourceRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TMS CreateAssociatedResourceRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "rules": [
      {
        "auto_delete_status": "value",
        "existing_resource_status": "value",
        "region_id": "value",
        "setting_name": "value",
        "tag_keys": [
          {}
        ]
      }
    ]
  }
}
```

```bash
hcloud TMS CreateAssociatedResourceRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rules.[N].setting_name
    string    规则的配置名称
  rules.[N].tag_keys.[N]
    array<string>    规则作的用标签范围。如果为空则表示对全部标签生效。
  rules.[N].existing_resource_status
    string    特性开关，规则是否在存量资源生效。
  rules.[N].auto_delete_status
    string    特性开关，主资源与子资源关系解除后是否自动删除子资源中与主资源标签键一致的标签。
  rules.[N].status
    string    规则状态
  rules.[N].region_id
    string    规则生效的区域Id
  errors.[N].error_code
    string    错误码
  errors.[N].error_msg
    string    错误消息
  errors.[N].setting_name
    string    规则的配置名称
  errors.[N].region_id
    string    region的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errors": [
    {
      "error_code": "TMS.0002",
      "error_msg": "Maximum 100 keys allowed.",
      "region_id": "cn-north-7",
      "setting_name": "rule:AssociatePublicip-DisassociatePublicip-TagServer:Ecs-Cloudservers:Vpc-Publicips"
    }
  ],
  "rules": [
    {
      "auto_delete_status": "enabled",
      "existing_resource_status": "enabled",
      "region_id": "cn-north-7",
      "setting_name": "rule:AttachVolume-DetachVolume-TagServer:Ecs-Cloudservers:Evs-Volumes",
      "status": "enabled",
      "tag_keys": [
        "key1",
        "key2"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
