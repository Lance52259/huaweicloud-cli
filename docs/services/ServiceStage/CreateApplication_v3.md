# CreateApplication

应用是一个功能相对完备的业务系统，由一个或多个特性相关的组件组成。

此API用来创建应用。


- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/cas/applications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    -
  --description
    optional    string    body    -
  --enterprise_project_id
    optional    string    body    -
  --labels.[N].key
    optional    string    body    -
  --labels.[N].value
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud ServiceStage CreateApplication/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage CreateApplication/v3 --skeleton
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
    "project_id": "value"
  }
}
```

```bash
hcloud ServiceStage CreateApplication/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    创建时间。
  creator
    string    -
  description
    string    -
  enterprise_project_id
    string    -
  id
    string    -
  labels
    array    -
  labels.key
    string    -
  labels.value
    string    -
  name
    string    -
  project_id
    string    -
  update_time
    integer    修改时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
