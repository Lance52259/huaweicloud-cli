# ShowCollectorChannel

展示采集通道

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/{{channel_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel_id
    required    string    path    采集通道ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowCollectorChannel/v1 --cli-profile=profileName --project_id=value --channel_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_by
    string    Iam用户ID
  description
    string    描述信息
  error
    string    **参数解释**:
    采集通道失败类型
    - SUCCESS 成功
    - FILE_UPLOAD_ERROR 文件上传失败
    - FILE_COPY_ERROR 文件复制失败
    - FILE_ZIP_ERROR 文件压缩失败
    - SALT_EXECUTE_ERROR Salt执行出错
    
    **约束限制**
    不涉及
    **取值范围**:
    - SUCCESS
    - FILE_UPLOAD_ERROR
    - FILE_COPY_ERROR
    - FILE_ZIP_ERROR
    - SALT_EXECUTE_ERROR
    
    **默认值**
    不涉及
  group_id
    string    UUID
  input.[N]
    array<string>    相关描述信息
  nodes.[N].args.[N].key
    string    键
  nodes.[N].args.[N].value
    string    值
  nodes.[N].node_id
    string    UUID
  nodes.[N].node_status
    string    **参数解释**:
    节点状态
    - RUN 运行
    - STOP 停止
    
    **约束限制**
    不涉及
    **取值范围**:
    - RUN
    - STOP
    
    **默认值**
    不涉及
  operation_status
    string    **参数解释**:
    采集通道部署的进度
    - READY 等待部署
    - START 开始部署
    - SUCCESS 部署成功
    - FAIL 部署失败
    
    **约束限制**
    不涉及
    **取值范围**:
    - READY
    - START
    - SUCCESS
    - FAIL
    
    **默认值**
    不涉及
  output.[N]
    array<string>    相关描述信息
  parser_id
    string    UUID
  parser_name
    string    所属租户名称
  title
    string    相关标题
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_by": "0997a2e55700f3171ffdc014a8249457",
  "description": "",
  "group_id": "94e44a23-2673-4779-9517-f3b1ee451e7c",
  "input": [
    {
      "children": [],
      "connection_module_id": "8e70986f-9a4f-4aef-a693-ec50747a8bf4",
      "fields": [
        {
          "name": "mode",
          "other": "null",
          "template_field_id": "926867ed-e31f-4766-911b-bad57f0c436a",
          "type": "string",
          "value": "server"
        },
        {
          "name": "port",
          "other": "null",
          "template_field_id": "a784d1d7-e049-4602-a7a8-c8cc1bff8c65",
          "type": "number",
          "value": "6666"
        },
        {
          "name": "codec",
          "other": "null",
          "template_field_id": "4d839ce2-485c-4a93-b778-fd02b6ad308e",
          "type": "string",
          "value": "json"
        },
        {
          "name": "type",
          "other": "null",
          "template_field_id": "774ce36f-6a46-4114-9d9f-6fba83590fd7",
          "type": "string",
          "value": "tcp"
        }
      ],
      "module_id": "d50a6f78-53f3-4814-8e34-7cb80ecb98fe",
      "name": "tcp",
      "template_id": "d51164ad-40a4-4b26-9b9d-d454da34adec"
    }
  ],
  "nodes": [
    {
      "args": [
        {
          "key": "#service_url",
          "value": "192.168.0.49"
        }
      ],
      "node_id": "95cf3f44fd144595b84c5957fde4d739",
      "node_status": "RUN"
    }
  ],
  "operation_status": "SUCCESS",
  "output": [
    {
      "children": [],
      "connection_module_id": "2dcaadc1-83a1-442f-bbd2-7e88d0b05c69",
      "fields": [
        {
          "name": "type",
          "other": "null",
          "template_field_id": "8a767f76-9009-4197-8b34-341c81eaca44",
          "type": "string",
          "value": "tenant"
        },
        {
          "name": "pipeId",
          "other": "fa4dad11-ed76-4fff-911d-7bedfe80ce03",
          "template_field_id": "8a767f76-9009-4197-8b44-341c80eaca44",
          "type": "string",
          "value": "fa4dad11-ed76-4fff-911d-7bedfe80ce03"
        },
        {
          "name": "domain_name",
          "other": "null",
          "template_field_id": "2d5dfaed-c9d5-4e9b-b7a6-244001c3b3ee",
          "type": "string",
          "value": "hwstaff_p_SecCMCC"
        },
        {
          "name": "user_name",
          "other": "null",
          "template_field_id": "35c79e3b-595c-4328-927d-e181d9367393",
          "type": "string",
          "value": "deploy"
        },
        {
          "name": "user_password",
          "other": "null",
          "template_field_id": "35c79e3b-595c-4328-927d-e181d9367394",
          "type": "string",
          "value": ""
        }
      ],
      "module_id": "a5dde5f3-da13-4f1c-9b5b-f05df89517ff",
      "name": "pulsar",
      "template_id": "c4618e27-5c9c-45fc-9a70-e5c5a7ce49d8"
    }
  ],
  "parser_id": "a009aa99-3521-4ec0-8827-811e277515b1",
  "parser_name": "quick",
  "title": "honneypot-channel"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
