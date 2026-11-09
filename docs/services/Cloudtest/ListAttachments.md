# ListAttachments

查询附件列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /GT3KServer/v4/{{project_id}}/resources/{{resource_uri}}/attachments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_uri
    required    string    path    资源Uri
  --resource_type
    required    string    query    资源类型
```

## 请求示例

```bash
hcloud Cloudtest ListAttachments --cli-profile=profileName --project_id=value --resource_uri=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.value.[N].uri
    string    附件Uri
  result.value.[N].creator
    string    创建人
  result.value.[N].updator
    string    更新人
  result.value.[N].region
    string    逻辑region
  result.value.[N].doc_id
    string    文档id
  result.value.[N].parent_uri
    string    父节点Uri
  result.value.[N].parent_type
    string    父节点类型
  result.value.[N].file_name
    string    文件名
  result.value.[N].store_file_name
    string    保存文件名
  result.value.[N].file_path
    string    文件路径
  result.value.[N].file_size
    integer    文件大小
  result.value.[N].file_type
    string    文件类型
  result.value.[N].system_type
    string    系统区分：docman或testman
  result.value.[N].create_time
    string    创建时间
  result.value.[N].create_time_timestamp
    integer    创建时间时间戳
  result.value.[N].update_time
    string    更新时间
  result.value.[N].update_time_timestamp
    integer    更新时间时间戳
  result.value.[N].project_uuid
    string    项目id
  result.value.[N].related_type
    string    附件类型 0 本地上传  other 关联文档
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "value": [
      {
        "create_time": "string",
        "create_time_timestamp": 1660617231016,
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "doc_id": "ab7e0beacc35468da8e265b43404296e",
        "file_name": "新建文本文档.txt",
        "file_path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
        "file_size": 1111,
        "file_type": "txt",
        "parent_type": "TestCase",
        "parent_uri": "001rvamqvtp1",
        "project_uuid": "0000dbab7df44231a72bfa25a1259c73",
        "region": "cn-north-7",
        "related_type": "0",
        "store_file_name": "1626680359242499375.txt",
        "system_type": "docman",
        "update_time": "string",
        "update_time_timestamp": 1660617231016,
        "updator": "efdb403066474ab08836b9eeaaa23bca",
        "uri": "001rvamqvtp1"
      }
    ]
  },
  "server_address": "string",
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
