# ListRedislog

查询Redis运行日志列表。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/redislog`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --log_type
    required    string    query    返回日志的类型，当前仅支持Redis运行日志，类型为run
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS ListRedislog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListRedislog --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "log_type": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS ListRedislog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  file_list.[N].id
    string    日志的唯一标识
  file_list.[N].file_name
    string    运行日志文件名
  file_list.[N].group_name
    string    分片名称
  file_list.[N].replication_ip
    string    采集运行日志所在副本的IP
  file_list.[N].status
    string    获取运行日志状态
  file_list.[N].time
    string    运行日志采集的日期，格式为"yyyy-MM-dd"
  file_list.[N].backup_id
    string    日志文件的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_list": [
    {
      "file_name": "redis_192.168.0.142_2021-04-16.log",
      "id": "e79f2d97-e972-41f2-b51c-d18f65f39a45",
      "status": "succeed",
      "time": "2021-04-16"
    }
  ],
  "total_num": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4800",
  "error_msg": "Invalid logType."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
