# CreateEvaluationProject

创建评估项目。评估项目分2个阶段：采集、评估。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/evaluation-projects`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --evaluation_project_name
    required    string    body    评估项目名称。长度为5-50个字符，以英文字母开头，英文字母或数字结束，允许包含下划线和中划线。不允许重复。
  --objects_type_info.is_select_all_objects_type
    required    boolean    body    是否选择全部object类型。取值为true时，不包含USER。
  --schemas_info.is_select_all_schemas
    required    boolean    body    是否选择全部schema。
  --source_db_info.connection_string
    required    string    body    连接字符串。
  --source_db_info.password
    required    string    body    用户密码。
  --source_db_info.source_db_type
    required    string    body    数据库类型。
  --source_db_info.source_db_version
    required    string    body    数据库版本。
    （注意：该字段的值是数据库类型source_db_type对应的版本，当前支持以下组合：
    ORACLE-11g；
    ORACLE-12c；
    ORACLE-18c；
    ORACLE-19c。）
  --source_db_info.user_name
    required    string    body    用户名。
  --objects_type_info.objects_type_list.[N]
    optional    array<string>    body    需要评估的object类型列表。is_select_all_objects_type为false时必填。
  --schemas_info.schemas_list.[N]
    optional    array<string>    body    需要评估的源库schema列表。is_select_all_schemas为false时，必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud UGO CreateEvaluationProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UGO CreateEvaluationProject --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "evaluation_project_name": "string",
    "objects_type_info": {
      "is_select_all_objects_type": true,
      "objects_type_list": [
        {}
      ]
    },
    "schemas_info": {
      "is_select_all_schemas": true,
      "schemas_list": [
        {}
      ]
    },
    "source_db_info": {
      "connection_string": "string",
      "password": "string",
      "source_db_type": "ORACLE",
      "source_db_version": "11g",
      "user_name": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UGO CreateEvaluationProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
