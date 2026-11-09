# PutOfficialEvents

发布官方事件到事件通道。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/official/sources/{{source_name}}/events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --source_name
    required    string    path    事件源名称
  --events.[N].data
    optional    object    body    事件的负载内容，采用datacontenttype字段指定的格式，内容字段遵循dataschema字段的描述
  --events.[N].datacontenttype
    optional    string    body    事件内容格式，采用MIME格式，遵循RFC2046，参考https://tools.ietf.org/html/rfc2046
  --events.[N].dataschema
    optional    string    body    事件内容模型定义的URI，遵循RFC3986，参考https://tools.ietf.org/html/rfc3986#section-4.3
  --events.[N].id
    optional    string    body    事件唯一标识串，同一个事件来源里必须唯一
  --events.[N].source
    optional    string    body    事件来源上下文标识串，source+id可以唯一确定一个事件。采用URI-Reference格式，参考https://tools.ietf.org/html/rfc3986#section-4.1
  --events.[N].specversion
    optional    string    body    CloudEvents协议版本，格式为major.minor
  --events.[N].subject
    optional    string    body    事件发生的主题或对象，用以标识哪个具体对象发生了当前事件
  --events.[N].time
    optional    string    body    事件发生UTC日期时间，相同来源的事件格式相同，遵循RFC3339，格式需满足2018-04-05T17:31:00Z，参考https://tools.ietf.org/html/rfc3339
  --events.[N].type
    optional    string    body    事件类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EG PutOfficialEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG PutOfficialEvents --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "events": [
      {
        "data": {
          "name": "value"
        },
        "datacontenttype": "application/json",
        "dataschema": "https://github.com/cloudevents/cloudevent.json",
        "id": "r652c3f4e52c4eab89265b7a09ae6196",
        "source": "https://example.com/storage/tenant/container",
        "specversion": "1.0",
        "subject": "mynewfile.jpg",
        "time": "2018-04-05T17:31:00Z",
        "type": "blob_created"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "source_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EG PutOfficialEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failed_count
    integer    发布失败的事件个数
  events.[N].error_code
    string    发布失败的错误码
  events.[N].error_msg
    string    发布失败的原因
  events.[N].event_id
    string    事件唯一标识串
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "event_id": "r652c3f4e52c4eab89265b7a09ae6196"
    }
  ],
  "failed_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
