# ExportResources

导出资产列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/resources/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释：**
    语言，参考值：zh-cn、en-us
    **约束限制：**
    不涉及
    **取值范围：**
    zh-cn：中文环境
    en-us：英文环境
    **默认取值：**
    不涉及
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --type
    required    string    query    资产类型
  --provider
    optional    string    query    资产提供商
  --title.[N]
    required    array<string>    body    key
  --data_object_filters_form.condition.conditions.[N].data.[N]
    optional    array<string>    body    表达式内容
  --data_object_filters_form.condition.conditions.[N].name
    optional    string    body    表达式名称
  --data_object_filters_form.condition.logics.[N]
    optional    array<string>    body    表达式名称
  --data_object_filters_form.from_date
    optional    string    body    搜索开始时间，例如：2023-02-20T00:00:00.000Z
  --data_object_filters_form.limit
    optional    integer    body    分页大小
  --data_object_filters_form.offset
    optional    integer    body    偏移量
  --data_object_filters_form.order
    optional    string    body    排序方式：DESC | ASC
  --data_object_filters_form.sort_by
    optional    string    body    排序字段：create_time | update_time
  --data_object_filters_form.to_date
    optional    string    body    搜索结束时间，例如：2023-02-27T23:59:59.999Z
```

## 请求示例

1. 执行 `hcloud SecMaster ExportResources/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ExportResources/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data_object_filters_form": {
      "condition": {
        "conditions": [
          {
            "data": [
              {}
            ],
            "name": "value"
          }
        ],
        "logics": [
          {}
        ]
      },
      "from_date": "value",
      "limit": 1,
      "offset": 1,
      "order": "value",
      "sort_by": "value",
      "to_date": "value"
    },
    "title": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "provider": "value",
    "type": "value"
  }
}
```

```bash
hcloud SecMaster ExportResources/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        资产列表导出结果文件
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"resource.xlsx"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
