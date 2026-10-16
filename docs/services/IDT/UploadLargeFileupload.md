# UploadLargeFileupload

上传大文件

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/upload/uploadLargeFile`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    required    string    query    应用Id
  --attributeName
    required    string    query    属性名称
  --files
    required    array    query    文件列表
  --modelName
    required    string    query    模型名称
  --storageType
    required    integer    query    存储类型
  --username
    required    string    query    用户名
  --checkCode
    optional    string    query    检查编码
  --chunk
    optional    integer    query    分段
  --dataType
    optional    string    query    数据类型
  --docId
    optional    string    query    文档ID
  --fileId
    optional    string    query    文件ID
  --fileName
    optional    string    query    文件名
  --file
    optional    file    formData    文件
```

## 请求示例

1. 执行 `hcloud IDT UploadLargeFileupload --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT UploadLargeFileupload --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "appName": "value"
  },
  "query": {
    "applicationId": "value",
    "attributeName": "value",
    "checkCode": "value",
    "chunk": 1,
    "dataType": "value",
    "docId": "value",
    "fileId": "value",
    "fileName": "value",
    "files": [
      "value1"
    ],
    "modelName": "value",
    "storageType": 1,
    "username": "value"
  }
}
```

```bash
hcloud IDT UploadLargeFileupload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N]
    array<object>    响应主数据
  errors.[N].args.[N]
    array<object>    异常参数
  errors.[N].code
    string    错误码
  errors.[N].detailMessage
    string    异常详细信息
  errors.[N].message
    string    异常信息
  pageInfo.curPage
    integer    当前页
  pageInfo.pageSize
    integer    每页大小
  pageInfo.totalPages
    integer    总页数
  pageInfo.totalRows
    integer    总行数
  result
    string    请求结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {}
  ],
  "errors": [
    {
      "args": [
        {}
      ],
      "code": "string",
      "detailMessage": "string",
      "message": "string"
    }
  ],
  "pageInfo": {
    "curPage": 0,
    "pageSize": 0,
    "totalPages": 0,
    "totalRows": 0
  },
  "result": "string"
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
