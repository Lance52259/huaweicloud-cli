# ListDataobjectRelations

查询关联数据对象列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_type}}/{{data_object_id}}/{{related_dataclass_type}}/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_object_id
    required    string    path    关联主体数据对象的id
  --dataclass_type
    required    string    path    关联主体数据对象所属数据类，小写复数，如告警为alerts，事件为incidents
  --related_dataclass_type
    required    string    path    被关联的数据对象所属数据类，小写复数，如告警为alerts，事件为incidents
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    表达式内容
  --condition.conditions.[N].name
    optional    string    body    表达式名称
  --condition.logics.[N]
    optional    array<string>    body    表达式名称
  --from_date
    optional    string    body    搜索开始时间，例如：2023-02-20T00:00:00.000Z
  --limit
    optional    integer    body    分页大小
  --offset
    optional    integer    body    偏移量
  --order
    optional    string    body    排序方式：DESC | ASC
  --sort_by
    optional    string    body    排序字段：create_time | update_time
  --to_date
    optional    string    body    搜索结束时间，例如：2023-02-27T23:59:59.999Z
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ListDataobjectRelations/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListDataobjectRelations/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "from_date": "2023-02-20T00:00:00.000Z",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "create_time",
    "to_date": "2023-02-27T23:59:59.999Z"
  },
  "path": {
    "data_object_id": "value",
    "dataclass_type": "value",
    "project_id": "value",
    "related_dataclass_type": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster ListDataobjectRelations/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  total
    integer    总数
  size
    integer    分页大小
  page
    integer    分页的页码
  success
    boolean    是否成功
  data.[N].create_time
    string    记录时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object
    object    数据对象
  data.[N].dataclass_ref.id
    string    数据类唯一标识，UUID格式，最大36个字符
  data.[N].dataclass_ref.name
    string    数据类名称
  data.[N].format_version
    integer    格式版本
  data.[N].id
    string    事件唯一标识，UUID格式，最大36个字符
  data.[N].project_id
    string    当前项目的id
  data.[N].update_time
    string    更新时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].version
    integer    版本
  data.[N].workspace_id
    string    当前的工作空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2023-02-25T12:00:29.623Z+0800",
      "data_object": {
        "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
        "title": "demo_title"
      },
      "dataclass_ref": {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
        "name": "Alert"
      },
      "format_version": 1,
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca626",
      "update_time": "2023-02-27T20:28:53.001Z+0800",
      "version": 0,
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca624"
    }
  ],
  "message": "message",
  "page": 0,
  "size": 10,
  "success": true,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
