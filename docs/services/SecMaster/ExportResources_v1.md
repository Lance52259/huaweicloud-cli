# ExportResources

导出资产列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/resources/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ExportResources/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ExportResources/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster ExportResources/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
