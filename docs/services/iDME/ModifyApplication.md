# ModifyApplication

本接口用于修改工业数字模型驱动引擎（Industrial Digital Model Engine，简称iDME）的应用。

- 云服务：iDME（iDME）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/apps/{{app_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud iDME ModifyApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDME ModifyApplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_user_list": [
      {
        "id": "string",
        "name": "string"
      }
    ],
    "description": "asda",
    "description_en": "",
    "id": "d341b56b014346dc82c5a880fc100259",
    "permission_control": ""
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud iDME ModifyApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
