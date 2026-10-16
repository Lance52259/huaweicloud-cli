# ListDatasets

分页查询数据集列表

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/datasets`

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
  --instance_id
    required    string    path    **参数解释:**
    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
    **约束限制:**
    不涉及
    **取值范围:**
    不涉及
    **默认取值:**
    不涉及
  --format
    optional    string    query    数据格式	描述文件的组织方式：行存储/文本/图片/音频/视频/自定义
  --limit
    optional    integer    query    **参数解释:**
    查询返回条数。
    **约束限制:**
    取值为0~1000
    **取值范围:**
    取值为0~1000
    **默认取值:**
    1000
  --marker
    optional    string    query    **参数解释:**
    查询的起始记录ID。
    **约束限制:**
    长度为0~256个字符
    **取值范围:**
    长度为0~256个字符
    **默认取值:**
    不涉及
  --name_partern
    optional    string    query    **参数解释:** 冗余字段，后续删除。数据集名称通配符，用于模糊查询。 **约束限制:** 只能包含中文、字母、数字和_|*.-特殊字符，且长度为1~256个字符。 **取值范围:** 长度为1~256个字符
  --name_pattern
    optional    string    query    **参数解释:** 数据集名称通配符，用于模糊查询。 **约束限制:** 只能包含中文、字母、数字和_|*.-特殊字符，且长度为1~256个字符。 **取值范围:** 长度为1~256个字符
  --reverse_page
    optional    boolean    query    **参数解释:**
    是否查询上一页。
    **约束限制:**
    不涉及
    **取值范围:**
    不涉及
    **默认取值:**
    false
```

## 请求示例

1. 执行 `hcloud LakeFormation ListDatasets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListDatasets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "catalog_name": "value",
    "database_name": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "format": "value",
    "limit": 1,
    "marker": "value",
    "name_partern": "value",
    "name_pattern": "value",
    "reverse_page": true
  }
}
```

```bash
hcloud LakeFormation ListDatasets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datasets.[N].catalog_name
    string    catalog名称
  datasets.[N].catalog_id
    string    catalogID
  datasets.[N].dataset_name
    string    数据集名称
  datasets.[N].dataset_id
    string    DatasetID
  datasets.[N].description
    string    数据集描述信息。最大长度为4000个字符。
  datasets.[N].database_name
    string    数据库名称。
  datasets.[N].database_id
    string    数据库ID。
  datasets.[N].storage_type
    string    数据集存储类型：EXTERNAL-外置存储,MANAGED-系统托管存储
  datasets.[N].dataset_format.format
    string    文件格式：
    ROW-行存储文件,
    TEXT-无格式文本文件,
    IMAGE-图片文件,
    AUDIO-音频文件,
    VIDEO-视频文件,
    CUSTOM-其他文件
  datasets.[N].dataset_format.content_types.[N]
    array<string>    文件内容类型。行存文件格式,format为ROW时设置,可选值: CSV-Comma Separated Values文件,JSONL-Json对象行文件,AVRO-AVRO行存文件
    图片文件格式，format为IMAGE时设置,可选值: JPG-JPG图片,PNG-PNG图片,TIFF-TIFF图片
    音频文件格式，format为AUDIO时设置,可选值: WAV-WAV音频,MP3-MP3音频,FLAC-FLAC音频
    视频文件格式，format为VIDEO时设置,可选值: MP4-MP4视频,MOV-MOV视频,AVI-AVI视频
  datasets.[N].owner
    string    Dataset所有者
  datasets.[N].owner_type
    string    所有者类型,USER-用户,GROUP-组,ROLE-角色。LakeFormation服务一期实例响应Body无该参数。
  datasets.[N].owner_source
    string    所有者来源,IAM-云用户,SAML-联邦,LDAP-ld用户,LOCAL-本地用户,AGENTTENANT-委托,OTHER-其它。LakeFormation服务一期实例响应Body无该参数。
  datasets.[N].location
    string    外置存储类型的元数据存储位置
  datasets.[N].properties.{*}
    string    数据集其他属性
  datasets.[N].create_time
    string    数据集创建时间
  datasets.[N].update_time
    string    数据集修改时间
  page_info.current_count
    integer    本次返回的对象个数
  page_info.next_marker
    string    下一页查询地址
  page_info.previous_marker
    string    上一页查询地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datasets": [
    {
      "catalog_id": "string",
      "catalog_name": "catalog1",
      "create_time": "2024-02-28T08:28:08.584Z",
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
      "update_time": "2024-02-28T08:28:08.584Z"
    }
  ],
  "page_info": {
    "current_count": 2000,
    "next_marker": "006f492b-xxxx",
    "previous_marker": "003e6eba-xxxx"
  }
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
