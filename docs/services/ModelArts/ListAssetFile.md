# ListAssetFile

查询数据集文件列表接口用于在ModelArts平台上获取指定资产关联的文件列表信息。
该接口适用于以下场景：当用户需要浏览或检索某一资产下的文件资源时，可以通过此接口分页查询文件列表。使用该接口的前提条件是用户已具备项目访问权限，并已知目标资产的ID。若资产不存在或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/assets/{{asset_id}}/resources/file-path`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    **参数解释**：资产id。
    **约束限制**：1-36字符，英文字母，数字，下划线，中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --max_keys
    optional    integer    query    **参数解释**：列举对象的最大数目，返回的对象列表将是按照字典顺序的最多前max_keys个对象。
    **约束限制**：1-1000。
    **取值范围**：不涉及。
    **默认取值**：1000。
  --prefix
    optional    string    query    **参数解释**：列举桶内对象列表时，指定一个前缀，限定返回的对象名必须带有prefix前缀。
    **约束限制**：1-1024位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ListAssetFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListAssetFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "asset_id": "value",
    "project_id": "value"
  },
  "query": {
    "max_keys": 1,
    "prefix": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ListAssetFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  contents.[N].owner.id
    string    **参数解释**：对象拥有者的DomainId。
    **取值范围**：不涉及。
  contents.[N].owner.display_name
    string    **参数解释**：对象拥有者的名称。
    **取值范围**：不涉及。
  contents.[N].etag
    string    **参数解释**：对象的base64编码的128位MD5摘要。ETag是对象内容的唯一标识，可以通过该值识别对象内容是否有变化。比如上传对象时ETag为A，下载对象时ETag为B，则说明对象内容发生了变化。实际的ETag是对象的哈希值。ETag只反映变化的内容，而不是其元数据。上传的对象或拷贝操作创建的对象，通过MD5加密后都有唯一的ETag。
    **约束限制**：当对象是服务端加密的对象时，ETag值不是对象的MD5值，而是通过服务端加密计算出的唯一标识。
    **取值范围**：长度为32的字符串。
  contents.[N].type
    string    **参数解释**：对象类型。
    **约束限制**：非Normal对象时返回。
    **取值范围**：不涉及。
  contents.[N].key
    string    **参数解释**：对象名。对象名是对象在存储桶中的唯一标识。对象名是对象在桶中的完整路径，路径中不包含桶名。
    **取值范围**：长度大于0且不超过1024的字符串。
  contents.[N].last_modified
    string    **参数解释**：对象最近一次被修改的时间（UTC时间）。
    **约束限制**：日期格式为ISO8601的格式。
    **取值范围**：不涉及。
  contents.[N].size
    integer    **参数解释**：对象的字节数。
    **取值范围**：0~48.8TB，单位：字节。
  contents.[N].storage_class
    string    **参数解释**：对象的存储类型。
    **取值范围**：不涉及。
  is_truncated
    boolean    **参数解释**：表明本次返回的结果列表是否被截断。“true”表示本次没有返回全部结果；“false”表示本次已经返回了全部结果。
    **取值范围**：true,false。
  marker
    string    **参数解释**：列举桶内对象列表时，指定一个标识符，作为列举时的起始位置，从该标识符以后按对象名的字典顺序返回对象列表。
    **取值范围**：长度大于0且不超过1024的字符串。
  next_marker
    string    **参数解释**：如果本次没有返回全部结果，响应请求中将包含此字段，用于标明本次请求列举到的最后一个对象。后续请求可以指定Marker等于该值来列举剩余的对象。
    **取值范围**：长度大于0且不超过1024的字符串。
  max_keys
    integer    **参数解释**：列举对象的最大数目，返回的对象列表将是按照字典顺序的最多前max_keys个对象。
    **取值范围**：1-1000。
  bucket_name
    string    **参数解释**：本次请求的桶名。
    **约束限制**：桶的名字需全局唯一，不能与已有的任何桶名称重复，包括其他用户创建的桶。
      桶命名规则如下：
      - 3～63个字符，数字或字母开头，支持小写字母、数字、“-”、“.”。
      - 禁止使用IP地址。
      - 禁止以“-”或“.”开头及结尾。
      - 禁止两个“.”相邻（如：“my..bucket”）。
      - 禁止“.”和“-”相邻（如：“my-.bucket”和“my.-bucket”）。
      - 同一用户在同一个区域多次创建同名桶不会报错，创建的桶属性以第一次请求为准。
    **取值范围**：不涉及。
  prefix
    string    **参数解释**：列举桶内对象列表时，指定一个前缀，限定返回的对象名必须带有prefix前缀。
    **取值范围**：不涉及。
  common_prefixes.[N]
    array<string>    **参数解释**：列举桶内对象列表时，指定前缀列表，限定返回的对象名必须带有prefix前缀。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket_name": "string",
  "common_prefixes": [
    "string"
  ],
  "contents": [
    {
      "etag": "string",
      "key": "string",
      "last_modified": "string",
      "owner": {
        "display_name": "string",
        "id": "string"
      },
      "size": 12041,
      "storage_class": "string",
      "type": "string"
    }
  ],
  "is_truncated": false,
  "marker": "string",
  "max_keys": 1000,
  "next_marker": "string",
  "prefix": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
