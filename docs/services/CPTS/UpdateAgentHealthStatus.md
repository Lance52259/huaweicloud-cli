# UpdateAgentHealthStatus

全链路压测探针上报健康状态

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/stress/agents/{{agent_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_id
    required    integer    path    探针id
  --update_time
    required    integer    body    探针上次获取全链路应用的更新时间戳（单位：毫秒）
```

## 请求示例

```bash
hcloud CPTS UpdateAgentHealthStatus --cli-profile=profileName --project_id=value --agent_id=1 --update_time=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  extend
    object    扩展信息
  result.id
    integer    全链路应用id
  result.status
    string    全链路应用状态，枚举值：CREATING，FAILED，NORMAL，DELETE
  result.update_time
    integer    全链路应用更新时间
  result.result.agent_id
    integer    探针id
  result.result.db_enable
    boolean    是否开启数据库影子规则
  result.result.db_shadow_repository
    string    数据库影子库名称
  result.result.db_shadow_type
    string    数据库影子库类型
  result.result.log_level
    string    日志级别，枚举值：INFO，DEBUG，WARN，ERROR
  result.result.log_path
    string    日志路径
  result.result.main_switch
    boolean    影子规则开关
  result.result.redis_enable
    boolean    是否开启redis影子库规则
  result.result.redis_shadow_key_prefix
    string    redis影子库key前缀
  result.result.redis_shadow_repository
    string    redis影子库名称
  result.result.redis_shadow_type
    string    redis影子库类型
  result.result.kafka_enable
    boolean    kafka影子规则开关
  result.result.kafka_shadow_topic_prefix
    string    kafka影子topic前缀
  result.result.app_log_level
    string    应用日志等级（ALL/TRACE/DEBUG/INFO/WARN/ERROR/OFF）
  result.result.app_log_path
    string    应用日志路径
  result.result.mock_rule_list.[N].service_type
    string    服务类型（当前只支持http）
  result.result.mock_rule_list.[N].request_url
    string    请求地址
  result.result.mock_rule_list.[N].request_method
    string    请求方式（GET/POST/PUT/DELET/PATCH）
  result.result.mock_rule_list.[N].redirect_url
    string    重定向地址
  result.result.mock_rule_list.[N].mock_strategy
    string    mock策略（redirect/json）
  result.result.mock_rule_list.[N].enable
    boolean    是否启用
  result.result.mock_rule_list.[N].name
    string    规则名称
  result.result.mock_rule_list.[N].project_id
    string    项目id
  result.result.mock_rule_list.[N].id
    integer    规则id
  result.result.mock_rule_list.[N].response_header.{*}
    string    自定义响应头
  result.result.mock_rule_list.[N].response_body
    string    自定义响应体
  result.result.mock_rule_list.[N].response_time
    integer    自定义响应时长
  result.result.mock_rule_list.[N].response_code
    integer    自定义响应码
  result.result.clickhouse_enable
    boolean    clickhouse影子规则开关
  result.result.clickhouse_shadow_type
    string    clickhouse影子规则类型
  result.result.clickhouse_shadow_repository
    string    clickhouse影子库映射信息
  result.result.pulsar_enable
    boolean    是否开启pulsar影子库规则
  result.result.pulsar_shadow_topic_prefix
    string    pulsar影子库前缀
  result.result.extensions
    string    自定义配置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "string",
  "extend": {},
  "message": "string",
  "result": {
    "id": 0,
    "result": {
      "agent_id": 0,
      "app_log_level": "string",
      "app_log_path": "string",
      "clickhouse_enable": true,
      "clickhouse_shadow_repository": "string",
      "clickhouse_shadow_type": "string",
      "db_enable": false,
      "db_shadow_repository": "",
      "db_shadow_type": "",
      "extensions": "{\\\"ext1\\\":\\\"val1\\\",\\\"ext2\\\":\\\"val2\\\"}",
      "kafka_enable": true,
      "kafka_shadow_topic_prefix": "string",
      "log_level": "INFO",
      "log_path": "/opt/cloud/logs/",
      "main_switch": false,
      "mock_rule_list": [
        {
          "enable": true,
          "id": 1,
          "mock_strategy": "redirect",
          "name": "test",
          "project_id": "d61111bc87a5429283677286922222",
          "redirect_url": "https://cde.com",
          "request_method": "GET",
          "request_url": "https://abc.com",
          "response_body": "string",
          "response_code": 0,
          "response_header": {
            "{*}": "string"
          },
          "response_time": 0,
          "service_type": "http"
        }
      ],
      "pulsar_enable": true,
      "pulsar_shadow_topic_prefix": "string",
      "redis_enable": false,
      "redis_shadow_key_prefix": "",
      "redis_shadow_repository": "",
      "redis_shadow_type": ""
    },
    "status": "string",
    "update_time": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
