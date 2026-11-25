# ExportDataServiceZip

全量导出包含API的EXCEL压缩文件。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service/export/zip`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --api_specific_type_str
    optional    string    body    API取数方式。
  --authorization_status_type
    optional    string    body    -
  --create_user
    optional    string    body    API创建人名称。
  --description
    optional    string    body    API描述。
  --end_time
    optional    string    body    API创建结束时间。
  --name
    optional    string    body    API名称。
  --publish_status_type
    optional    string    body    API发布状态。
  --start_time
    optional    string    body    API创建开始时间。
  --table_name
    optional    string    body    API所使用到的数据库表名。
  --tags.[N]
    optional    array<string>    body    API标签列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ExportDataServiceZip --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ExportDataServiceZip --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_specific_type_str": "API_SPECIFIC_TYPE_CONFIGURATION",
    "authorization_status_type": "NO_AUTHORIZATION_REQUIRED",
    "create_user": "string",
    "description": "string",
    "end_time": "string",
    "name": "string",
    "publish_status_type": "PUBLISHED",
    "start_time": "string",
    "table_name": "string",
    "tags": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ExportDataServiceZip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
