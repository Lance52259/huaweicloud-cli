# ShowSparkJobLog

该API用于查询批处理作业的后台日志。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/batches/{{batch_id}}/log`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --batch_id
    required    string    path    批处理作业的ID。
  --from
    optional    integer    query    起始日志的行号，默认显示最后100行日志。如果日志不足100行，从0行开始显示。
  --index
    optional    integer    query    当提交的作业进行重试时，会有多个driver日志。index用于指定driver日志的索引号，默认为0。需与type参数一起使用。
  --size
    optional    integer    query    查询日志的数量。
  --type
    optional    string    query    当type填写driver时，输出Spark Driver日志。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ShowSparkJobLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ShowSparkJobLog --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "batch_id": "value",
    "project_id": "value"
  },
  "query": {
    "from": 1,
    "index": 1,
    "size": 1,
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ShowSparkJobLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  from
    integer    日志起始索引。
  id
    string    批处理作业的id。
  log.[N]
    array<string>    显示当前批处理作业日志。
  total
    integer    日志的总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "from": 0,
  "id": "0a324461-d9d9-45da-a52a-3b3c7a3d809e",
  "log": [
    "string"
  ],
  "total": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
