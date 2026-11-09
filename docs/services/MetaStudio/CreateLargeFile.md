# CreateLargeFile

该接口用于创建大文件（超过5G），获取分段上传URL。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/large-files`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --asset_file_category
    required    string    body    文件在资产中的分类。每种资产类型包含的文件分类不同。
    * MAIN：主文件
    * OTHER：其他文件
    * PACKAGE：打包后的资产文件
  --asset_id
    required    string    body    资产ID。
  --file_name
    required    string    body    文件名，不区分大小写，最大长度256，最小长度1。
  --file_type
    required    string    body    文件类型（默认提取文件后缀）。
  --file_multipart_count
    optional    integer    body    ORI4K文件分段上传数量，默认值为1
  --file_size
    optional    integer    body    文件总的大小，最小1，最大536870912000。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreateLargeFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateLargeFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_file_category": "OTHER",
    "asset_id": "8cb2f48a2cb006154794741933421100",
    "file_multipart_count": 2,
    "file_name": "a.jpg",
    "file_size": 1024,
    "file_type": "jpg"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio CreateLargeFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_id
    string    文件ID。
  upload_urls.[N]
    array<string>    文件分段上传URL。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_id": "b2f8a9e9c39b6dc7ed4c0cfd67366c6a",
  "upload_urls": [
    "https://{endpoint}:443/0d697589d98091f12f92c0073501cd79/942e65a5fd219a2e01fb08d881cfadb9/ori4k.zip?AccessKeyId=BHFSP0ZDGFL6BLGHCNPK\u0026Expires=1695532670\u0026partNumber=1\u0026uploadId=0000018AC154BC218415213228194267\u0026Signature=FrLhTRdhMjpAFVb%2Ff%2BcGJQgvjlw%3D",
    "https://{endpoint}:443/0d697589d98091f12f92c0073501cd79/942e65a5fd219a2e01fb08d881cfadb9/ori4k.zip?AccessKeyId=BHFSP0ZDGFL6BLGHCNPK\u0026Expires=1695532670\u0026partNumber=2\u0026uploadId=0000018AC154BC218415213228194267\u0026Signature=FrLhTRdhMjpAFVb%2Ff%2BcGJQgvjlw%3D"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
