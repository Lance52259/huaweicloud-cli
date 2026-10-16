# ListTemplates

查询模板列表

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/templates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --limit
    optional    integer    query    单次请求的条数，取值范围1到100，默认取值10
  --offset
    optional    integer    query    偏移量，默认取值0，最大取值100
  --type
    optional    string    query    模板类型，取值为系统预置或者自定义，取值范围：system,custom
```

## 请求示例

1. 执行 `hcloud BCC ListTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud BCC ListTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总条数
  templates.[N].template_id
    string    模板ID
  templates.[N].template_name
    string    模板名称
  templates.[N].template_type
    string    模板类型枚举
  templates.[N].create_time
    string    模板创建时间
  templates.[N].last_update_time
    string    最后更新时间
  templates.[N].template_contents.[N]
    array<string>    模板项
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "templates": [
    {
      "create_time": "string",
      "last_update_time": "string",
      "template_contents": [
        "task-details"
      ],
      "template_id": "string",
      "template_name": "string",
      "template_type": "system"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
