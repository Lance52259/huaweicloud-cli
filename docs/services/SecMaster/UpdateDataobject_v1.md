# UpdateDataobject

编辑数据对象

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_name}}/{{data_object_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_object_id
    required    string    path    关联主体数据对象的id
  --dataclass_name
    required    string    path    关联主体数据对象所属数据类名称，小写复数，如告警为alerts，事件为incidents
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --batch_ids.[N]
    optional    array<string>    body    唯一标识ID
  --data_object
    optional    object    body    数据对象
  --trigger_flag
    optional    boolean    body    触发标志
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateDataobject/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateDataobject/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "batch_ids": [
      {}
    ],
    "data_object": {
      "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "title": "标题示例"
    },
    "trigger_flag": false
  },
  "path": {
    "data_object_id": "value",
    "dataclass_name": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateDataobject/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  success
    boolean    是否成功
  data.create_time
    string    记录时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.data_object
    object    数据对象
  data.dataclass_ref.id
    string    数据类唯一标识，UUID格式，最大36个字符
  data.dataclass_ref.name
    string    数据类名称
  data.format_version
    integer    格式版本
  data.id
    string    事件唯一标识，UUID格式，最大36个字符
  data.project_id
    string    当前项目的id
  data.update_time
    string    更新时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.version
    integer    版本
  data.workspace_id
    string    当前的工作空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "create_time": "2026-01-09T14:33:41.507Z+0800",
    "data_object": {
      "create_by": "demo_user",
      "create_time": "2026-01-09T14:33:41.507Z+0800",
      "id": "c17d411f-a0c0-4645-a90e-7f133aaee10c",
      "name": "demo_new_name",
      "order_weight": 0,
      "parent_id": "0",
      "project_id": "81fee81ab75a48a7b38e6586868688e7",
      "update_time": "2026-01-09T14:33:41.798Z+0800",
      "workspace_id": "0b254664-3ba5-43d3-bf08-bec2df4b6d3c"
    },
    "dataclass_ref": {
      "id": "11c07979-ed8e-3701-92dc-6377696b844e",
      "name": "Department"
    },
    "format_version": 0,
    "id": "c17d411f-a0c0-4645-a90e-7f133aaee10c",
    "project_id": "",
    "update_time": "2026-01-09T14:33:41.798Z+0800",
    "version": 0,
    "workspace_id": ""
  },
  "message": "message",
  "success": false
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
