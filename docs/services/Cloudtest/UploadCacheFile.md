# UploadCacheFile

上传附件

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_id}}/resources/temp-attachments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --override
    optional    boolean    query    是否覆盖同名文件
  --parent_type
    optional    string    query    附件挂载资源类型
  --parent_uri
    optional    string    query    附件挂载资源Uri
  --file
    required    file    formData    上传的对象的内容。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest UploadCacheFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest UploadCacheFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "override": true,
    "parent_type": "value",
    "parent_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest UploadCacheFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.uri
    string    附件Uri
  result.value.path
    string    文件路径
  result.value.project_id
    string    项目ID
  result.value.file_path
    string    文件路径
  result.value.file_type
    string    文件类型
  result.value.doc_name
    string    文档名
  result.value.store_name
    string    保存文件名
  result.value.doc_id
    integer    文档id
  result.value.doc_size
    string    文档大小
  result.value.related_type
    string    相关类型
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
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
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "doc_id": 0,
      "doc_name": "版本搬迁_sourcePaths.txt",
      "doc_size": "11kb",
      "file_path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
      "file_type": "txt",
      "path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
      "project_id": "0000dbab7df44231a72bfa25a1259c73",
      "related_type": "0",
      "store_name": "1626680359242499375.txt",
      "uri": "001rvamqvtp1"
    }
  },
  "server_address": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
