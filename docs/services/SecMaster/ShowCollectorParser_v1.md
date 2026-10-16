# ShowCollectorParser

获取采集解析器详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers/{{parser_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --parser_id
    required    string    path    解析器 ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowCollectorParser/v1 --cli-profile=profileName --project_id=value --parser_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  channel_refer_count
    integer    数值
  description
    string    描述信息
  modules.[N]
    array<string>    相关描述信息
  parser_id
    string    UUID
  title
    string    相关标题
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "channel_refer_count": 0,
  "description": "euleros parser",
  "modules": [
    {
      "children": [],
      "fields": [
        {
          "name": "match",
          "other": "null",
          "template_field_id": "fee0e54e-65ac-416e-a0eb-16d3eadff23d",
          "type": "hash",
          "value": "{\"message\":\"\u003c\\\\d+\u003e%{SYSLOGTIMESTAMP:[logtime]} %{GREEDYDATA:[hostname]} %{GREEDYDATA:[logtype]}(?:\\\\[%{POSINT:[count]}\\\\])?: %{GREEDYDATA:[description]}\"}"
        }
      ],
      "module_id": "3e79767c-124a-4707-82bd-bcef3d344fd7",
      "name": "grok",
      "template_id": "df481433-c901-4064-9870-df943de28806"
    },
    {
      "children": [],
      "fields": [
        {
          "name": "add_field",
          "other": "null",
          "template_field_id": "c83b8bdc-cab1-47c8-993e-2f9a118059ac",
          "type": "hash",
          "value": "{\"[ops][csvc]\":\"euleros\",\"[ops][source]\":\"euleros_log\",\"[ops][ver]\":\"1.0.1\"}"
        }
      ],
      "module_id": "de4d7361-6a71-442c-b84c-fbc442a2d57f",
      "name": "mutate",
      "template_id": "8ef8bd91-d23e-400a-9cd4-4bad5a725ae6"
    },
    {
      "children": [],
      "fields": [
        {
          "name": "rename",
          "other": "null",
          "template_field_id": "f9c5fb46-671a-4a10-bbda-04cf768a12bc",
          "type": "hash",
          "value": "{\"message\":\"__raw\"}"
        }
      ],
      "module_id": "095697af-5ec9-4915-b299-8f992c990c3b",
      "name": "mutate",
      "template_id": "8ef8bd91-d23e-400a-9cd4-4bad5a725ae6"
    },
    {
      "children": [],
      "fields": [
        {
          "name": "remove_field",
          "other": "null",
          "template_field_id": "47e92a59-be7b-46d9-a054-bad1f2cb6789",
          "type": "array",
          "value": "[\"message\",\"@version\",\"host\"]"
        }
      ],
      "module_id": "bae6f490-adb2-4491-b576-f15811b9a2e5",
      "name": "mutate",
      "template_id": "8ef8bd91-d23e-400a-9cd4-4bad5a725ae6"
    }
  ],
  "parser_id": "7ffae05a-60b2-4d8a-aa99-4268571b3871",
  "title": "euleros parser"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
