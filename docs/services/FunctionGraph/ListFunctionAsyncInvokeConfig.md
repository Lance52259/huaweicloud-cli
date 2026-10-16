# ListFunctionAsyncInvokeConfig

获取指定函数所有版本的异步配置列表。。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/async-invoke-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --limit
    optional    string    query    每页显示的条目数量。
    - 如果不提供该值或者提供的值等于0，则使用默认值：10，最大值100，大于100取值100。
    - 如果该值小于0，则返回参数错误。
  --marker
    optional    string    query    上一次查询到的最后的记录位置。
```

## 请求示例

```bash
hcloud FunctionGraph ListFunctionAsyncInvokeConfig --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  async_invoke_configs.[N].func_urn
    string    函数URN。
  async_invoke_configs.[N].max_async_event_age_in_seconds
    integer    消息最大存活时长，取值范围[60，86400]。单位：秒。
  async_invoke_configs.[N].max_async_retry_attempts
    integer    异步调用失败后的最大重试次数，默认值为3。取值范围[0，8]。
  async_invoke_configs.[N].destination_config.on_success.destination
    string    目标类型。
    
    - OBS：通知到OBS服务。
    - SMN：通知到SMN服务。
    - DIS：通知到DIS服务。
    - FunctionGraph： 通知到函数服务。
  async_invoke_configs.[N].destination_config.on_success.param
    string    通知目标服务对应参数,json字符串。
    
    - OBS：包含bucket桶，对象目录前缀prefix，对象默认expires过期时间[0~365]天，0默认不过期。
    - SMN：包含smn 主题topic_urn。
    - DIS：包含DIS 通道名stream_name。
    - FunctionGraph：包含func_urn，函数urn
  async_invoke_configs.[N].destination_config.on_failure.destination
    string    目标类型。
    
    - OBS：通知到OBS服务。
    - SMN：通知到SMN服务。
    - DIS：通知到DIS服务。
    - FunctionGraph： 通知到函数服务。
  async_invoke_configs.[N].destination_config.on_failure.param
    string    通知目标服务对应参数,json字符串。
    
    - OBS：包含bucket桶，对象目录前缀prefix，对象默认expires过期时间[0~365]天，0默认不过期。
    - SMN：包含smn 主题topic_urn。
    - DIS：包含DIS 通道名stream_name。
    - FunctionGraph：包含func_urn，函数urn
  async_invoke_configs.[N].created_time
    string    异步调用配置的创建时间。
  async_invoke_configs.[N].last_modified
    string    异步调用配置的最后更改时间。
  async_invoke_configs.[N].enable_async_status_log
    boolean    开启异步调用状态持久化
  count
    integer    列表总数。
  page_info.next_marker
    integer    下一次读取位置
  page_info.previous_marker
    integer    上一次读取位置
  page_info.current_count
    integer    当前页总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "async_invoke_configs": [
    {
      "count": 2,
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
      "func_urn": "urn:fss:{region}:5691ba790e2b46ceb38316xxxxxxxxxx:function:default:test_async:latest",
      "last_modified": "2021-03-04T14:50:02+08:00",
      "max_async_event_age_in_seconds": 60,
      "max_async_retry_attempts": 1,
      "page_info": {
        "current_count": 2,
        "next_marker": 2,
        "previous_marker": 0
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
