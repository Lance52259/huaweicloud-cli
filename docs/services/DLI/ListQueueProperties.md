# ListQueueProperties

获取队列配置的属性

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/queues/{{queue_name}}/properties`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_name
    required    string    path    队列名称
  --limit
    optional    integer    query    每页显示条数
  --offset
    optional    integer    query    偏移量
```

## 请求示例

```bash
hcloud DLI ListQueueProperties --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    -
  message
    string    -
  properties
    array    -
  properties.key
    string    返回属性值对应的key值: computeEngine.maxInstances, 队列能启动的最大spark driver数量; computeEngine.maxPrefetchInstance, 队列预先启动的最大spark driver数量; job.maxConcurrent,单个spark driver能同时运行的最大任务数量; multipleSc.support,是否支持设置多个spark driver; job.saveJobResultToJobBucket, 是否使用作业桶保存SQL查询结果，true代表开启; computeEngine.spark.nativeEnabled, 是否使用DLI Native;
  properties.value
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "ok",
  "properties": [
    {
      "key": "computeEngine.maxInstance",
      "value": "2"
    },
    {
      "key": "computeEngine.maxPrefetchInstance",
      "value": "1"
    },
    {
      "key": "job.maxConcurrent",
      "value": "32"
    },
    {
      "key": "multipleSc.support",
      "value": "true"
    }
  ]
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
