# BatchCheckPermission

批量鉴权

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/policies/check-permission`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
  --access_request.[N].action
    required    string    body    权限信息,ALL,CREATE,ALTER,DROP,DESCRIBE,EXEC,CREATE_DATABASE,LIST_DATABASE,CREATE_TABLE,LIST_TABLE,CREATE_FUNC,LIST_FUNC,REGISTER_MODEL,LIST_MODEL,CREATE_DATASET,LIST_DATASET,READ_DATASET,WRITE_DATASET,INSERT,UPDATE,DELETE,SELECT,READ,WRITE,OPERATE,USE
  --access_request.[N].principal.[N].principal_name
    required    string    body    主体名
  --access_request.[N].principal.[N].principal_source
    required    string    body    主体来源
    IAM云用户
    SAML联邦
    LDAP ld用户
    LOCAL 本地用户
  --access_request.[N].principal.[N].principal_type
    required    string    body    主体类型
    USER用户
    GROUP组
    ROLE角色
    SHARE共享
    OTHER其它
  --access_request.[N].resource.resource_type
    required    string    body    元数据资源类型,CATALOG,DATABASE,TABLE,FUNC,MODEL,COLUMN,URI,DATASET
  --access_request.[N].resource.catalog
    optional    string    body    catalog名称。只能包含字母、数字和下划线，且长度为1~256个字符。
  --access_request.[N].resource.column
    optional    string    body    列名称。只能包含中文、字母、数字和_-+*\(), 特殊字符，且长度为1~767个字符。
  --access_request.[N].resource.columns.[N]
    optional    array<string>    body    列名称列表
  --access_request.[N].resource.database
    optional    string    body    数据库名称。只能包含中文、字母、数字和下划线，且长度为1到128个字符。
  --access_request.[N].resource.dataset
    optional    string    body    数据集名称。
  --access_request.[N].resource.function
    optional    string    body    函数名称。只能包含字母、数字和下划线，且长度为1~256个字符。
  --access_request.[N].resource.model
    optional    string    body    模型名称。
  --access_request.[N].resource.table
    optional    string    body    表名称。只能包含中文、字母、数字和下划线，且长度为1~256个字符。
  --access_request.[N].resource.uri
    optional    string    body    URI
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation BatchCheckPermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation BatchCheckPermission --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_request": [
      {
        "action": "ALTER",
        "principal": [
          {
            "principal_name": "user1",
            "principal_source": "IAM",
            "principal_type": "USER"
          }
        ],
        "resource": {
          "catalog": "catalog1",
          "column": "c1",
          "columns": [
            {}
          ],
          "database": "db1",
          "dataset": "dataset1",
          "function": "func1",
          "model": "model1",
          "resource_type": "CATALOG",
          "table": "tb1",
          "uri": "string"
        }
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation BatchCheckPermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].check_result
    boolean    对应输入策略的检查结果
  [N].error_message
    string    错误信息
  [N].data_filters.[N]
    array<string>    行过滤条件列表。
  [N].data_masks.[N].data_mask_type
    string    data mask type：REDACT修订， HASH哈希加密，PARTIAL_MASK部分掩码，NULLIFY用NULL值替换原值，UNMASKED原样显示，DATA_ONLY_SHOW_YEAR仅显示日期字符串的年份部分，CUSTOM自定义脱敏规则。
  [N].data_masks.[N].data_mask
    string    遮掩规则选项。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "check_result": false,
    "error_message": "test error message"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "error_code": null,
    "error_msg": null,
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
