# DiscoverEventSchemaFromData

事件模型自动发现

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/schema-discover`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --
    optional    string    body    {
      "description": "通过事件数据发现事件模型的请求",
      "type": "object",
      "required": [
        "event"
      ],
      "properties": {
        "event": {
          "description": "事件数据内容",
          "type": "string",
          "maxLength": 1024,
          "example": "{\"fileName\": \"one.jpg\", \"fileSize\": 1048576}"
        },
        "format": {
          "description": "事件模型格式类型",
          "type": "string",
          "default": "JSON_SCHEMA_DRAFT_6",
          "enum": [
            "JSON_SCHEMA_DRAFT_6"
          ]
        }
      }
    }
```

## 请求示例

```bash
hcloud EG DiscoverEventSchemaFromData --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本页数量
  items.[N].id
    string    事件模型ID
  items.[N].name
    string    事件模型名称，租户下唯一
  items.[N].description
    string    事件模型描述
  items.[N].compatibility
    string    事件模型兼容性
  items.[N].provider_type
    string    提供方类型，OFFICIAL：官方事件源；CUSTOM：自定义事件源
  items.[N].format
    string    事件模型格式
  items.[N].number_of_versions
    integer    事件模型版本数
  items.[N].event_type_id
    string    事件类型ID
  items.[N].event_type_name
    string    事件类型名称
  items.[N].event_source_id
    string    事件源ID
  items.[N].event_source_name
    string    事件源名称
  items.[N].event_source_label
    string    事件源标签
  items.[N].created_time
    string    创建时间
  items.[N].updated_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "compatibility": "NONE",
      "created_time": "2021-12-09 09:00:00",
      "description": "文件上传事件模型定义",
      "event_source_id": "95630215-05af-4ef7-9eb9-c3c075bbbdec",
      "event_source_label": "智能边缘云 IEC",
      "event_source_name": "HC.IEC",
      "event_type_id": "0cdbba1c-ab7c-4644-b4ac-5ddfc183af94",
      "event_type_name": "CBH:CloudTrace:SystemAction",
      "format": "OPENAPI_3_0",
      "id": "2a0ee4f2-78a4-4122-80af-7455e37f64ee",
      "name": "file.upload",
      "number_of_versions": 1,
      "provider_type": "CUSTOM",
      "updated_time": "2021-12-09 09:00:00"
    }
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
