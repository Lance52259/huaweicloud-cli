# UpdateFunctionAsyncInvokeConfig

设置函数异步配置信息。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/async-invoke-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --destination_config.on_failure.destination
    optional    string    body    目标类型。
    
    - OBS：通知到OBS服务。
    - SMN：通知到SMN服务。
    - DIS：通知到DIS服务。
    - FunctionGraph： 通知到函数服务。
  --destination_config.on_failure.param
    optional    string    body    通知目标服务对应参数,json字符串。
    
    - OBS：包含bucket桶，对象目录前缀prefix，对象默认expires过期时间[0~365]天，0默认不过期。
    - SMN：包含smn 主题topic_urn。
    - DIS：包含DIS 通道名stream_name。
    - FunctionGraph：包含func_urn，函数urn
  --destination_config.on_success.destination
    optional    string    body    目标类型。
    
    - OBS：通知到OBS服务。
    - SMN：通知到SMN服务。
    - DIS：通知到DIS服务。
    - FunctionGraph： 通知到函数服务。
  --destination_config.on_success.param
    optional    string    body    通知目标服务对应参数,json字符串。
    
    - OBS：包含bucket桶，对象目录前缀prefix，对象默认expires过期时间[0~365]天，0默认不过期。
    - SMN：包含smn 主题topic_urn。
    - DIS：包含DIS 通道名stream_name。
    - FunctionGraph：包含func_urn，函数urn
  --enable_async_status_log
    optional    boolean    body    开启异步调用状态持久化
  --log_group_id
    optional    string    body    自定义日志查询组id。
  --log_group_name
    optional    string    body    自定义日志查询组名称。
  --log_stream_id
    optional    string    body    自定义日志查询流id。
  --log_stream_name
    optional    string    body    自定义日志查询流名称。
  --max_async_event_age_in_seconds
    optional    integer    body    消息最大存活时长，取值范围[1，86400]，单位：秒，默认值为3600。
  --max_async_retry_attempts
    optional    integer    body    异步调用失败后的最大重试次数，默认值为1。取值范围[0，3]。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph UpdateFunctionAsyncInvokeConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph UpdateFunctionAsyncInvokeConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "destination_config": {
      "on_failure": {
        "destination": "OBS",
        "param": "{\"bucket\":\"fgs-invoke\",\"prefix\":\"/function1/\",\"expires\":1}"
      },
      "on_success": {
        "destination": "OBS",
        "param": "{\"bucket\":\"fgs-invoke\",\"prefix\":\"/function1/\",\"expires\":1}"
      }
    },
    "enable_async_status_log": false,
    "log_group_id": "string",
    "log_group_name": "string",
    "log_stream_id": "string",
    "log_stream_name": "string",
    "max_async_event_age_in_seconds": 60,
    "max_async_retry_attempts": 3
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph UpdateFunctionAsyncInvokeConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  func_urn
    string    函数URN。
  max_async_event_age_in_seconds
    integer    消息最大存活时长，取值范围[60，86400]。单位：秒。
  max_async_retry_attempts
    integer    异步调用失败后的最大重试次数，默认值为3。取值范围[0，8]。
  destination_config.on_success.destination
    string    目标类型。
    
    - OBS：通知到OBS服务。
    - SMN：通知到SMN服务。
    - DIS：通知到DIS服务。
    - FunctionGraph： 通知到函数服务。
  destination_config.on_success.param
    string    通知目标服务对应参数,json字符串。
    
    - OBS：包含bucket桶，对象目录前缀prefix，对象默认expires过期时间[0~365]天，0默认不过期。
    - SMN：包含smn 主题topic_urn。
    - DIS：包含DIS 通道名stream_name。
    - FunctionGraph：包含func_urn，函数urn
  destination_config.on_failure.destination
    string    目标类型。
    
    - OBS：通知到OBS服务。
    - SMN：通知到SMN服务。
    - DIS：通知到DIS服务。
    - FunctionGraph： 通知到函数服务。
  destination_config.on_failure.param
    string    通知目标服务对应参数,json字符串。
    
    - OBS：包含bucket桶，对象目录前缀prefix，对象默认expires过期时间[0~365]天，0默认不过期。
    - SMN：包含smn 主题topic_urn。
    - DIS：包含DIS 通道名stream_name。
    - FunctionGraph：包含func_urn，函数urn
  created_time
    string    异步调用配置的创建时间。
  last_modified
    string    异步调用配置的最后更改时间。
  enable_async_status_log
    boolean    开启异步调用状态持久化
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "2021-03-04T14:50:02+08:00",
  "destination_config": {
    "on_failure": {
      "destination": "FunctionGraph",
      "param": "{\"func_urn\":\"urn:fss:{region}:5691ba790e2b46ceb38316xxxxxxxxxx:function:default:testPython:latest\"}"
    },
    "on_success": {
      "destination": "FunctionGraph",
      "param": "{\"func_urn\":\"urn:fss:{region}:5691ba790e2b46ceb38316xxxxxxxxxx:function:default:testPython:latest\"}"
    }
  },
  "func_urn": "urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194xxxxxxxxxx:function:default:test:latest",
  "last_modified": "2021-03-04T14:50:02+08:00",
  "max_async_event_age_in_seconds": 60,
  "max_async_retry_attempts": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
