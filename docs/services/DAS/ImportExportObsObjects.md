# ImportExportObsObjects

获取OBS对象列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/obs/objects`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --bucket_name
    optional    string    query    桶名称
  --marker
    optional    string    query    标记
  --max_keys
    optional    integer    query    最大返回对象数
  --prefix
    optional    string    query    前缀
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ImportExportObsObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ImportExportObsObjects --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "bucket_name": "value",
    "marker": "value",
    "max_keys": 1,
    "prefix": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ImportExportObsObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bucket_name
    string    OBS桶名
  marker
    string    列举桶内对象列表时，指定一个标识符，作为列举时的起始位置
  next_marker
    string    如果本次没有返回全部结果，响应请求中将包含此字段，用于标明本次请求列举到的最后一个对象
  truncated
    boolean    表明本次请求是否返回了全部结果
  max_keys
    integer    列举对象的最大数目
  prefix
    string    列举桶内对象列表时，指定一个前缀
  common_prefixes.[N]
    array<string>    分组信息
  contents.[N].object_key
    string    对象的名称
  contents.[N].content_length
    integer    对象文件的大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
