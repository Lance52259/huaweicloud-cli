# ListFunctionStatistics

获取指定时间段的函数运行指标。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/{{func_urn}}/statistics/{{period}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --func_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --period
    required    string    path    获取最近多少分钟内函数执行的指标。
```

## 请求示例

```bash
hcloud FunctionGraph ListFunctionStatistics --cli-profile=profileName --project_id=value --func_urn=value --period=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count.[N].timestamp
    integer    时间戳
  count.[N].value
    number    值
  duration.[N].timestamp
    integer    时间戳
  duration.[N].value
    number    值
  fail_count.[N].timestamp
    integer    时间戳
  fail_count.[N].value
    number    值
  max_duration.[N].timestamp
    integer    时间戳
  max_duration.[N].value
    number    值
  min_duration.[N].timestamp
    integer    时间戳
  min_duration.[N].value
    number    值
  reject_count.[N].timestamp
    integer    时间戳
  reject_count.[N].value
    number    值
  function_error_count.[N].timestamp
    integer    时间戳
  function_error_count.[N].value
    number    值
  system_error_count.[N].timestamp
    integer    时间戳
  system_error_count.[N].value
    number    值
  reserved_instance_num.[N].timestamp
    integer    时间戳
  reserved_instance_num.[N].value
    number    值
  concurrency_num.[N].timestamp
    integer    时间戳
  concurrency_num.[N].value
    number    值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 2
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 950
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "fail_count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 0
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "max_duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 740
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "min_duration": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 210
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ],
  "reject_count": [
    {
      "timestamp": 1596679200000,
      "value": -1
    },
    {
      "timestamp": 1596682800000,
      "value": 0
    },
    {
      "timestamp": 1596686400000,
      "value": -1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
