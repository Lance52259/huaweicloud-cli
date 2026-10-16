# CreateCustomfields

创建工作项类型自定义字段

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v3/{{project_id}}/custom-fields`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --memo
    required    string    body    描述
  --name
    required    string    body    字段名称
  --options
    required    string    body    字段选项
  --scrum_type
    required    string    body    工作项类型
  --type
    required    string    body    自定义字段类型 可选类型  textArea|select|radio|text|checkbox|date|time_date|number
```

## 请求示例

1. 执行 `hcloud ProjectMan CreateCustomfields --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CreateCustomfields --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "memo": "value",
    "name": "value",
    "options": "value",
    "scrum_type": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan CreateCustomfields --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  options
    string    字段选项
  region
    string    系统字段
  id
    integer    字段ID
  identifier
    string    字段ID
  project_id
    integer    项目ID
  tracker_id
    integer    工作项类型id 2任务/Task,3缺陷/Bug,5Epic,6Feature,7Story
  custom_field
    string    系统字段名
  type
    string    字段类型
  name
    string    字段名称
  sort
    integer    系统字段
  memo
    string    字段描述
  created
    string    创建时间
  modified
    string    修改时间
  is_delete
    boolean    是否被删除
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n   \"options\": \"select1,select2\",\n   \"region\": \"southchina\",\n   \"id\": 1,\n   \"identifier\": \"81abca040032407bb62d52536d69ce2d\",\n   \"project_id\": 2282492,\n   \"tracker_id\": 3,\n   \"custom_field\": \"custom_field34\",\n   \"type\": \"select\",\n   \"name\": \"test\",\n   \"sort\": 1,\n   \"memo\": \"description\",\n   \"created\": \"2020-06-02T10:45:09Z\",\n   \"modified\": 1,\n   \"is_delete\": false\n }"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
