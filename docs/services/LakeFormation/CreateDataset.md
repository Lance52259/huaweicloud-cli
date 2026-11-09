# CreateDataset

创建数据集

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/datasets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --instance_id
    required    string    path    **参数解释:**
    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
    **约束限制:**
    不涉及
    **取值范围:**
    不涉及
    **默认取值:**
    不涉及
  --dataset_name
    required    string    body    数据集名称
  --storage_type
    required    string    body    数据集存储类型：EXTERNAL-外置存储,MANAGED-系统托管存储
    EXTERNAL类型的数据集不支持创建文件分组和文件元数据。
  --dataset_format.content_types.[N]
    optional    array<string>    body    文件内容类型。行存文件格式,format为ROW时设置,可选值: CSV-Comma Separated Values文件,JSONL-Json对象行文件,AVRO-AVRO行存文件
    图片文件格式，format为IMAGE时设置,可选值: JPG-JPG图片,PNG-PNG图片,TIFF-TIFF图片
    音频文件格式，format为AUDIO时设置,可选值: WAV-WAV音频,MP3-MP3音频,FLAC-FLAC音频
    视频文件格式，format为VIDEO时设置,可选值: MP4-MP4视频,MOV-MOV视频,AVI-AVI视频
  --dataset_format.format
    optional    string    body    文件格式：
    ROW-行存储文件,
    TEXT-无格式文本文件,
    IMAGE-图片文件,
    AUDIO-音频文件,
    VIDEO-视频文件,
    CUSTOM-其他文件
  --description
    optional    string    body    数据集描述信息。最大长度为4000个字符。
  --location
    optional    string    body    外置存储类型的元数据存储位置
  --owner
    optional    string    body    Dataset所有者
  --owner_source
    optional    string    body    所有者来源,IAM-云用户,SAML-联邦,LDAP-ld用户,LOCAL-本地用户,AGENTTENANT-委托,OTHER-其它。LakeFormation服务一期实例响应Body无该参数。
  --owner_type
    optional    string    body    所有者类型,USER-用户,GROUP-组,ROLE-角色。LakeFormation服务一期实例响应Body无该参数。
  --properties.{*}
    optional    string    body    数据集其他属性
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation CreateDataset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation CreateDataset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dataset_format": {
      "content_types": [
        {}
      ],
      "format": "ROW"
    },
    "dataset_name": "testfileset",
    "description": "string",
    "location": "obs://location/uri/",
    "owner": "testowner",
    "owner_source": "IAM",
    "owner_type": "USER",
    "properties": {
      "{*}": "value"
    },
    "storage_type": "EXTERNAL"
  },
  "path": {
    "catalog_name": "value",
    "database_name": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation CreateDataset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  catalog_name
    string    catalog名称
  catalog_id
    string    catalogID
  dataset_name
    string    数据集名称
  dataset_id
    string    DatasetID
  description
    string    数据集描述信息。最大长度为4000个字符。
  database_name
    string    数据库名称。
  database_id
    string    数据库ID。
  storage_type
    string    数据集存储类型：EXTERNAL-外置存储,MANAGED-系统托管存储
  dataset_format.format
    string    文件格式：
    ROW-行存储文件,
    TEXT-无格式文本文件,
    IMAGE-图片文件,
    AUDIO-音频文件,
    VIDEO-视频文件,
    CUSTOM-其他文件
  dataset_format.content_types.[N]
    array<string>    文件内容类型。行存文件格式,format为ROW时设置,可选值: CSV-Comma Separated Values文件,JSONL-Json对象行文件,AVRO-AVRO行存文件
    图片文件格式，format为IMAGE时设置,可选值: JPG-JPG图片,PNG-PNG图片,TIFF-TIFF图片
    音频文件格式，format为AUDIO时设置,可选值: WAV-WAV音频,MP3-MP3音频,FLAC-FLAC音频
    视频文件格式，format为VIDEO时设置,可选值: MP4-MP4视频,MOV-MOV视频,AVI-AVI视频
  owner
    string    Dataset所有者
  owner_type
    string    所有者类型,USER-用户,GROUP-组,ROLE-角色。LakeFormation服务一期实例响应Body无该参数。
  owner_source
    string    所有者来源,IAM-云用户,SAML-联邦,LDAP-ld用户,LOCAL-本地用户,AGENTTENANT-委托,OTHER-其它。LakeFormation服务一期实例响应Body无该参数。
  location
    string    外置存储类型的元数据存储位置
  properties.{*}
    string    数据集其他属性
  create_time
    string    数据集创建时间
  update_time
    string    数据集修改时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "catalog_id": "string",
  "catalog_name": "catalog1",
  "create_time": "2024-02-27T08:58:22.532Z",
  "dataset_format": {
    "content_types": [
      "PNG",
      "CSV"
    ],
    "format": "ROW"
  },
  "dataset_id": "string",
  "dataset_name": "testfileset",
  "description": "this is a fileset",
  "location": "obs://location/uri/",
  "owner": "testowner",
  "owner_source": "IAM",
  "owner_type": "USER",
  "properties": {
    "additionalProp1": "string",
    "additionalProp2": "string",
    "additionalProp3": "string"
  },
  "storage_type": "EXTERNAL",
  "update_time": "2024-02-27T08:58:22.532Z"
}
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
