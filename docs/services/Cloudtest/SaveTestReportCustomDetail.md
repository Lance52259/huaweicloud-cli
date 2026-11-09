# SaveTestReportCustomDetail

创建测试报告自定义模块

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_id}}/versions/{{version_uri}}/test-reports/{{report_uri}}/custom-infos`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_uri
    required    string    path    测试报告Uri
  --version_uri
    required    string    path    计划uri
  --attachments.[N].doc_id
    optional    string    body    文档id
  --attachments.[N].file_name
    optional    string    body    文件名
  --attachments.[N].file_path
    optional    string    body    文件路径
  --attachments.[N].file_size
    optional    integer    body    文件大小
  --attachments.[N].file_type
    optional    string    body    文件类型
  --attachments.[N].related_type
    optional    string    body    附件类型 0 本地上传  other 关联文档
  --attachments.[N].store_file_name
    optional    string    body    保存文件名
  --description
    optional    string    body    描述
  --name
    optional    string    body    测试报告自定义模块名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest SaveTestReportCustomDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest SaveTestReportCustomDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attachments": [
      {
        "doc_id": "ab7e0beacc35468da8e265b43404296e",
        "file_name": "文件名.txt",
        "file_path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
        "file_size": 592424,
        "file_type": "txt",
        "related_type": "0",
        "store_file_name": "1626680359242499375.txt"
      }
    ],
    "description": "描述",
    "name": "测试报告自定义模块名称"
  },
  "path": {
    "project_id": "value",
    "report_uri": "value",
    "version_uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest SaveTestReportCustomDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.[N].uri
    string    测试报告自定义模块Uri
  result.value.[N].name
    string    测试报告自定义模块名称
  result.value.[N].display
    integer    是否显示(0:否，1:是)
  result.value.[N].description
    string    描述
  result.value.[N].attachments.[N].uri
    string    附件Uri
  result.value.[N].attachments.[N].creator
    string    创建人
  result.value.[N].attachments.[N].updator
    string    更新人
  result.value.[N].attachments.[N].region
    string    逻辑region
  result.value.[N].attachments.[N].doc_id
    string    文档id
  result.value.[N].attachments.[N].parent_uri
    string    父节点Uri
  result.value.[N].attachments.[N].parent_type
    string    父节点类型
  result.value.[N].attachments.[N].file_name
    string    文件名
  result.value.[N].attachments.[N].store_file_name
    string    保存文件名
  result.value.[N].attachments.[N].file_path
    string    文件路径
  result.value.[N].attachments.[N].file_size
    integer    文件大小
  result.value.[N].attachments.[N].file_type
    string    文件类型
  result.value.[N].attachments.[N].system_type
    string    系统区分：docman或testman
  result.value.[N].attachments.[N].create_time
    string    创建时间
  result.value.[N].attachments.[N].create_time_timestamp
    integer    创建时间时间戳
  result.value.[N].attachments.[N].update_time
    string    更新时间
  result.value.[N].attachments.[N].update_time_timestamp
    integer    更新时间时间戳
  result.value.[N].attachments.[N].project_uuid
    string    项目id
  result.value.[N].attachments.[N].related_type
    string    附件类型 0 本地上传  other 关联文档
  result.value.[N].creator
    string    创建人ID
  result.value.[N].updator
    string    修改人ID
  result.value.[N].test_report_uri
    string    测试报告uri
  result.value.[N].create_time
    string    创建时间
  result.value.[N].create_timestamp
    integer    创建时间戳
  result.value.[N].creator_name
    string    创建人名
  result.value.[N].update_time
    string    修改时间
  result.value.[N].update_timestamp
    integer    修改时间戳
  result.value.[N].updator_name
    string    修改人名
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
    string    本次请求的受理的服务地址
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
    "value": [
      {
        "attachments": [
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
        ],
        "create_time": "string",
        "create_timestamp": 1660617231016,
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "creator_name": "张三",
        "description": "描述",
        "display": 0,
        "name": "测试报告自定义模块名称",
        "test_report_uri": "v9040000u5i18kjq",
        "update_time": "string",
        "update_timestamp": 1660617231016,
        "updator": "efdb403066474ab08836b9eeaaa23bca",
        "updator_name": "张三",
        "uri": "v9040000u5i18kjd"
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
