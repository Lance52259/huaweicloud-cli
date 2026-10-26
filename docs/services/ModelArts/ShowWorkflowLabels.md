# ShowWorkflowLabels

Workflow列表所有标签接口用于获取指定项目下所有工作流的标签信息。
该接口适用于以下场景：当用户需要了解项目中所有工作流的标签配置，以便进行资源管理和筛选时，可以通过此接口获取标签列表。使用该接口的前提条件是用户已登录并具有查看工作流标签的权限。响应消息体中包含每个工作流的标签信息，如标签键和值。若用户无权限或项目下无工作流，接口将返回相应的错误信息或空列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/workflows/labels`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    返回的数据条目数。
  --offset
    optional    integer    query    数据条目偏移量。
  --order
    optional    string    query    instance order
  --sort_by
    optional    string    query    指定排序字段。
    
    可选值：
    - user_name：IAM用户名称
    - create_time：创建时间
  --template_id
    optional    string    query    **参数解释**：工作流模板ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ShowWorkflowLabels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ShowWorkflowLabels --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "template_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ShowWorkflowLabels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<string>    **参数解释：** 返回标签数组。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  "label",
  "label2"
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
