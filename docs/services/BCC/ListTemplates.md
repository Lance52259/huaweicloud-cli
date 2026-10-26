# ListTemplates

查询模板列表

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/templates`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud BCC ListTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListTemplates --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC ListTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
