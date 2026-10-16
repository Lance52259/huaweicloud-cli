# ModifyApplication

本接口用于修改工业数字模型驱动引擎（Industrial Digital Model Engine，简称iDME）的应用。

- 云服务：iDME（iDME）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/apps/{{app_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID。
  --description
    required    string    body    应用的中文描述。
  --description_en
    required    string    body    应用的英文描述。
  --id
    required    string    body    应用ID。
  --app_user_list.[N].id
    optional    string    body    用户ID。
  --app_user_list.[N].name
    optional    string    body    用户名。
  --permission_control
    optional    string    body    app权限控制。
    - NONE：关闭权限校验
    - ALL：开启所有校验
```

## 请求示例

1. 执行 `hcloud iDME ModifyApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDME ModifyApplication --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_user_list": [
      {
        "id": "value",
        "name": "value"
      }
    ],
    "description": "value",
    "description_en": "value",
    "id": "value",
    "permission_control": "value"
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud iDME ModifyApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用ID。
  project_id
    string    项目ID。
  mark_for_delete
    integer    删除标记。
    - 0：未删除
    - 1：删除
  create_by
    string    创建人。
  create_time
    integer    创建时间。
  update_by
    string    更新人。
  update_time
    integer    更新时间。
  name_cn
    string    应用的中文名称。
  name_en
    string    应用的英文名称。
  desc_cn
    string    应用的中文描述。
  desc_en
    string    应用的英文描述。
  database_type
    string    应用的数据库类型。
  environment
    string    运行服务的环境标识。
  versions
    string    应用责任人。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_by": "",
  "create_time": 1685987901000,
  "database_type": "mysql",
  "desc_cn": "QDwqwq222",
  "desc_en": "qewqew222",
  "environment": "dev",
  "id": "",
  "mark_for_delete": 0,
  "name_cn": "wdqw222",
  "name_en": "QDwqwq222",
  "project_id": "",
  "update_by": "",
  "update_time": 1685987901000,
  "versions": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
