# ShowAgentConfig

全链路压测探针获取配置信息

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/stress/agents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --address
    required    string    body    探针的内网地址
  --app_id
    required    integer    body    应用id
  --version
    required    string    body    探针的版本
  --agent_id
    optional    string    body    探针id，非必填，不填是注册探针，填了是更新探针配置
  --alias
    optional    string    body    探针别名
```

## 请求示例

1. 执行 `hcloud CPTS ShowAgentConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS ShowAgentConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "address": "value",
    "agent_id": "value",
    "alias": "value",
    "app_id": 1,
    "version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPTS ShowAgentConfig --cli-profile=profileName --cli-jsonInput=request.json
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
  result.agent_id
    integer    探针id
  result.db_enable
    boolean    是否开启数据库影子规则
  result.db_shadow_repository
    string    数据库影子库名称
  result.db_shadow_type
    string    数据库影子库类型
  result.log_level
    string    日志级别，枚举值：INFO，DEBUG，WARN，ERROR
  result.log_path
    string    日志路径
  result.main_switch
    boolean    影子规则开关
  result.redis_enable
    boolean    是否开启redis影子库规则
  result.redis_shadow_key_prefix
    string    redis影子库key前缀
  result.redis_shadow_repository
    string    redis影子库名称
  result.redis_shadow_type
    string    redis影子库类型
  result.kafka_enable
    boolean    kafka影子规则开关
  result.kafka_shadow_topic_prefix
    string    kafka影子topic前缀
  result.app_log_level
    string    应用日志等级（ALL/TRACE/DEBUG/INFO/WARN/ERROR/OFF）
  result.app_log_path
    string    应用日志路径
  result.mock_rule_list.[N].service_type
    string    服务类型（当前只支持http）
  result.mock_rule_list.[N].request_url
    string    请求地址
  result.mock_rule_list.[N].request_method
    string    请求方式（GET/POST/PUT/DELET/PATCH）
  result.mock_rule_list.[N].redirect_url
    string    重定向地址
  result.mock_rule_list.[N].mock_strategy
    string    mock策略（redirect/json）
  result.mock_rule_list.[N].enable
    boolean    是否启用
  result.mock_rule_list.[N].name
    string    规则名称
  result.mock_rule_list.[N].project_id
    string    项目id
  result.mock_rule_list.[N].id
    integer    规则id
  result.mock_rule_list.[N].response_header.{*}
    string    自定义响应头
  result.mock_rule_list.[N].response_body
    string    自定义响应体
  result.mock_rule_list.[N].response_time
    integer    自定义响应时长
  result.mock_rule_list.[N].response_code
    integer    自定义响应码
  result.clickhouse_enable
    boolean    clickhouse影子规则开关
  result.clickhouse_shadow_type
    string    clickhouse影子规则类型
  result.clickhouse_shadow_repository
    string    clickhouse影子库映射信息
  result.pulsar_enable
    boolean    是否开启pulsar影子库规则
  result.pulsar_shadow_topic_prefix
    string    pulsar影子库前缀
  result.extensions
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
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
