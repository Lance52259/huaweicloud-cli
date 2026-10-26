# UpdateQueueProperty

更新队列属性

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/queues/{{queue_name}}/properties`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_name
    required    string    path    队列名称
  --properties
    optional    object    body    待更新属性
  --properties.computeEngine.maxInstance
    optional    integer    body    队列能启动的最大spark driver数量
  --properties.computeEngine.maxPrefetchInstance
    optional    integer    body    队列预先启动的最大spark driver数量
  --properties.computeEngine.spark.nativeEnabled
    optional    string    body    是否使用DLI Native。当前只涉及开启两种算子：Scan 和 Filter。修改现有队列的本属性，需要重启队列才会生效。
  --properties.job.maxConcurrent
    optional    integer    body    单个spark driver能同时运行的最大任务数量
  --properties.job.saveJobResultToJobBucket
    optional    string    body    是否使用作业桶保存SQL查询结果
  --properties.network.cidrInVpc
    optional    string    body    设置队列网段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI UpdateQueueProperty --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UpdateQueueProperty --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "properties": {
      "computeEngine": {
        "maxInstance": 1,
        "maxPrefetchInstance": 1,
        "spark": {
          "nativeEnabled": "value"
        }
      },
      "job": {
        "maxConcurrent": 1,
        "saveJobResultToJobBucket": "value"
      },
      "network": {
        "cidrInVpc": "value"
      }
    }
  },
  "path": {
    "project_id": "value",
    "queue_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI UpdateQueueProperty --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "string"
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
