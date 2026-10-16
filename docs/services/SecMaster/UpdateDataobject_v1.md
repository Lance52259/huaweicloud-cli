# UpdateDataobject

编辑数据对象

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_name}}/{{data_object_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SecMaster UpdateDataobject/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateDataobject/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "batch_ids": [
      {}
    ],
    "data_object": "value",
    "trigger_flag": true
  },
  "path": {
    "data_object_id": "value",
    "dataclass_name": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateDataobject/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
