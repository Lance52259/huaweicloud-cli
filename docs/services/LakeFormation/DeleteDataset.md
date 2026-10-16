# DeleteDataset

删除数据集

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/datasets/{{dataset_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    **参数解释:**
    catalog名称。
    **约束限制:**
    只能包含字母、数字和下划线，且长度为1~256个字符。
    **取值范围:**
    长度为1~256个字符
    **默认取值:**
    不涉及
  --database_name
    required    string    path    **参数解释:**
    数据库名称。
    **约束限制:**
    只能包含中文、字母、数字、下划线、中划线，且长度为1~128个字符。
    **取值范围:**
    长度为1~128个字符
    **默认取值:**
    不涉及
  --dataset_name
    required    string    path    **参数解释:**
    数据集名称。
    **约束限制:**
    只能包含中文、字母、数字和_-特殊字符，且长度为1~256个字符。
    **取值范围:**
    长度为1~256个字符
    **默认取值:**
    不涉及
  --instance_id
    required    string    path    **参数解释:**
    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
    **约束限制:**
    不涉及
    **取值范围:**
    不涉及
    **默认取值:**
    不涉及
  --delete_data
    optional    boolean    query    **参数解释:**
    是否删除dataset路径下的数据。
    **约束限制:**
    目前仅支持false。
    **取值范围:**
    不涉及
    **默认取值:**
    false
```

## 请求示例

1. 执行 `hcloud LakeFormation DeleteDataset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation DeleteDataset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "catalog_name": "value",
    "database_name": "value",
    "dataset_name": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "delete_data": true
  }
}
```

```bash
hcloud LakeFormation DeleteDataset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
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
