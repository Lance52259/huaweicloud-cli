# ListCollectorModuleRestrictions

列出采集模块规则

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/module-templates/restriction`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --template_ids.[N]
    required    array<string>    body    UUID
```

## 请求示例

1. 执行 `hcloud SecMaster ListCollectorModuleRestrictions/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListCollectorModuleRestrictions/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "template_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ListCollectorModuleRestrictions/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].fields.[N].default_value
    string    默认值
  [N].fields.[N].description
    string    描述信息
  [N].fields.[N].example
    string    示例
  [N].fields.[N].name
    string    规则名称
  [N].fields.[N].required
    boolean    是否必填
  [N].fields.[N].restrictions.[N].logic
    boolean    逻辑条件
  [N].fields.[N].restrictions.[N].title
    string    相关标题
  [N].fields.[N].restrictions.[N].type
    string    规则类型
  [N].fields.[N].restrictions.[N].value
    string    规则名称
  [N].fields.[N].template_field_id
    string    UUID
  [N].fields.[N].title
    string    相关标题
  [N].fields.[N].type
    string    规则类型
  [N].template_id
    string    UUID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "fields": [
      {
        "default_value": "server",
        "description": "Mode",
        "example": "mode=\u003e\"server\"",
        "name": "mode",
        "required": true,
        "restrictions": [
          {
            "logic": false,
            "title": "Server",
            "type": "option",
            "value": "server"
          }
        ],
        "template_field_id": "926867ed-e31f-4766-911b-bad57f0c436a",
        "title": "Mode",
        "type": "string"
      },
      {
        "default_value": "1025",
        "description": "Port",
        "example": "port=\u003e1025",
        "name": "port",
        "required": true,
        "restrictions": [
          {
            "logic": false,
            "title": "min",
            "type": "min",
            "value": "1025"
          },
          {
            "logic": false,
            "title": "max",
            "type": "max",
            "value": "65535"
          }
        ],
        "template_field_id": "a784d1d7-e049-4602-a7a8-c8cc1bff8c65",
        "title": "Port",
        "type": "number"
      },
      {
        "default_value": "plain",
        "description": "Codec",
        "example": "codec=\u003e\"plain\"",
        "name": "codec",
        "required": true,
        "restrictions": [
          {
            "logic": false,
            "title": "Json",
            "type": "option",
            "value": "json"
          },
          {
            "logic": false,
            "title": "Plain",
            "type": "option",
            "value": "plain"
          }
        ],
        "template_field_id": "4d839ce2-485c-4a93-b778-fd02b6ad308e",
        "title": "Codec",
        "type": "string"
      },
      {
        "default_value": "tcp",
        "description": "Type",
        "example": "type=\u003e\"tcp\"",
        "name": "type",
        "required": false,
        "template_field_id": "774ce36f-6a46-4114-9d9f-6fba83590fd7",
        "title": "Type",
        "type": "string"
      },
      {
        "default_value": "null",
        "description": "Ssl_cert",
        "example": "ssl_cert=\u003e\"/opt/123.cert\"",
        "name": "ssl_cert",
        "required": false,
        "template_field_id": "c68ff654-9f36-44f9-8e26-0613c06f4839",
        "title": "Ssl_cert",
        "type": "file"
      },
      {
        "default_value": "false",
        "description": "Ssl_enable",
        "example": "ssl_enable=\u003etrue",
        "name": "ssl_enable",
        "required": false,
        "restrictions": [
          {
            "logic": false,
            "title": "False",
            "type": "option",
            "value": "false"
          },
          {
            "logic": false,
            "title": "True",
            "type": "option",
            "value": "true"
          }
        ],
        "template_field_id": "ec928aae-fdda-4261-af9c-373ec5203ab5",
        "title": "Ssl_enable",
        "type": "boolean"
      },
      {
        "default_value": "",
        "description": "Ssl_key",
        "example": "ssl_key=\u003e\"/opt/123.cert\"",
        "name": "ssl_key",
        "required": false,
        "template_field_id": "5ea8b7b5-b773-4658-8c85-2241b1a19fc6",
        "title": "Ssl_key",
        "type": "file"
      },
      {
        "default_value": "",
        "description": "Ssl_key_passphrase",
        "example": "ssl_key_passphrase=\u003e\"\"",
        "name": "ssl_key_passphrase",
        "required": false,
        "template_field_id": "359ff2a8-7fab-4206-b7ba-590dbeb55682",
        "title": "Ssl_key_passphrase",
        "type": "string"
      }
    ],
    "template_id": "d51164ad-40a4-4b26-9b9d-d454da34adec"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
