# ShowExecutionResult

获取上次定时启停规则的执行情况。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cae/timer-rules/{{timer_rule_id}}/execution-results`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Environment-ID
    required    string    header    环境ID。     
    - 获取环境ID，通过《[云应用引擎API参考](https://support.huaweicloud.com/api-cae/ListEnvironments.html)》的“获取环境列表”章节获取环境信息。    
    - 请求响应成功后在响应体的items数组中的一个元素即为一个环境的信息，其中id字段即是环境ID。
  --X-Enterprise-Project-ID
    optional    string    header    企业项目ID。 
    - 创建环境时，环境会绑定企业项目ID。     
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。    
    - 该字段不传（或传为字符串“0”）时，则查询默认企业项目下的资源。
    
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
  --timer_rule_id
    required    string    path    定时启停规则ID。
```

## 请求示例

```bash
hcloud CAE ShowExecutionResult --cli-profile=profileName --project_id=value --X-Environment-ID=value --timer_rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“TimerRule”，该值不可修改。
  spec.last_execution_time
    string    启停策略执行时间。
  spec.items.[N].component_name
    string    组件名称。
  spec.items.[N].component_id
    string    组件ID。
  spec.items.[N].status
    string    组件执行启停的结果：failed/success。
  spec.items.[N].error_message
    string    组件执行启停的错误信息，如果执行结果为成功，则为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"TimerRule\",\n  \"spec\": \n  {\n    \"last_execution_time\": \"string\",\n    \"items\": [\n      {\n        \"component_name\": \"string\",\n        \"component_id\": \"string\",\n        \"status\": \"normal\",\n        \"error_message\": \"\",\n      },\n      {\n        \"component_name\": \"string\",\n        \"component_id\": \"string\",\n        \"status\": \"abnormal\",\n        \"error_message\": \"string\",\n      }\n    ]\n  }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
