# ModifyApplication

此API通过应用ID修改应用信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/cas/applications/{{application_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用id
  --description
    optional    string    body    -
  --enterprise_project_id
    optional    string    body    -
  --labels.[N].key
    optional    string    body    -
  --labels.[N].value
    optional    string    body    -
  --name
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud ServiceStage ModifyApplication/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ModifyApplication/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enterprise_project_id": "value",
    "labels": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "name": "value"
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ServiceStage ModifyApplication/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  component_count
    integer    组件个数。
  create_time
    integer    创建时间。
  creator
    string    创建人。
  description
    string    应用描述。
  enterprise_project_id
    string    企业项目ID。
  id
    string    应用ID。
  labels
    array    应用标签。
  labels.key
    string    标签名称。
  labels.value
    string    标签值。
  name
    string    应用名称。
  project_id
    string    项目ID。
  update_time
    integer    修改时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "component_count": 2,
  "create_time": 1571110516233,
  "creator": "demo_user",
  "description": "application_description",
  "enterprise_project_id": "0",
  "id": "14356608-381b-4700-9b2b-0a2f115fd5b7",
  "labels": [
    {
      "key": "application1",
      "value": "value1"
    }
  ],
  "name": "application_name",
  "project_id": "4c5fac143bc3459fae56789ead33a78a",
  "update_time": 1571110516233
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
