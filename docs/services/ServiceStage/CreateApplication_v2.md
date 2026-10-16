# CreateApplication

应用是一个功能相对完备的业务系统，由一个或多个特性相关的组件组成。

此API用来创建应用。


- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cas/applications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    应用名称。
  --description
    optional    string    body    应用描述。
  --enterprise_project_id
    optional    string    body    企业项目ID。默认值为0。
```

## 请求示例

```bash
hcloud ServiceStage CreateApplication/v2 --cli-profile=profileName --project_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
  name
    string    应用名称。
  project_id
    string    项目ID。
  unified_model
    string    是否统一模型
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
  "name": "application_name",
  "project_id": "4c5fac143bc3459fae56789ead33a78a",
  "unified_model": null,
  "update_time": 1571110516233
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
