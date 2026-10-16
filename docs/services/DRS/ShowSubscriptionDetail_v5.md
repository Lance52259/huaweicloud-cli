# ShowSubscriptionDetail

查询订阅任务详情，可以根据企业项目和任务ID查询各订阅任务详情。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/subscriptions/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DRS ShowSubscriptionDetail/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务id
  name
    string    任务名称
    约束：任务名称在4位到50位之间，不区分大小写，可以包含字母、数字、中划线或下划线，不能包括其他特殊字符。
    -	最小长度：4
    -	最大长度：50
  ip
    string    内网ip
  enterprise_project_id
    string    企业项目id
  status
    string    任务状态，取值：
    CONFIGURATION：配置中
    CREATING：创建中
    CREATE_FAILED：创建失败
    STARTJOBING：启动中
    STARTJOB_FAILED：任务启动失败
    SUBSCRIPTION_STARTED：正常
    SUBSCRIPTION_FAILED：异常
    DELETED：已删除
    FROZEN：冻结状态
    REBUILD_NODE_STARTED：订阅任务恢复中
    REBUILD_NODE_FAILED：订阅任务恢复失败
    NODE_UPGRADE_START：升级开始
    NODE_UPGRADE_COMPLETE：升级完成
    NODE_UPGRADE_FAILED：升级失败
  subscription_data_type.is_dml_subscribed
    boolean    数据操作语言，取值：
    true：订阅DML
    false：不订阅DML
  subscription_data_type.is_ddl_subscribed
    boolean    数据定义语言，取值：
    true：订阅DDL
    false：不订阅DDL
  source_endpoint.db_instance_id
    string    数据库实例id
  source_endpoint.name
    string    数据库名称
  source_endpoint.ip
    string    数据库内网ip
  source_endpoint.port
    integer    数据库端口
  source_endpoint.type
    string    数据库类型
  source_endpoint.user_name
    string    数据库用户名
  created_time
    string    创建时间，以时间戳表示
  begin_time
    string    开始时间，以时间戳表示
  now_time
    string    当前时间，以时间戳表示
  engine_type
    string    链路类型，当前仅支持“mysql”
  charge_info.charge_mode
    string    计费模式，取值：
     - on_demand: 按需
     - period: 包周期
  charge_info.period_type
    string    订购周期类型，“charge_mode”为“period”时生效，且为必选值。取值：
     - month: 包月
     - year: 包年
  charge_info.period_num
    integer    订购时长，“charge_mode”为“period”时生效，且为必选值，指定订购的时间。
    当“period_type”为“month”时，取值为1~9。
    当“period_type”为“year”时，取值为1~3和5。
  charge_info.is_auto_renew
    boolean    是否自动续订，创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。取值：
     - true: 自动续订
     - false: 不自动续订
  charge_info.is_auto_pay
    boolean    是否自动支付，创建包周期时可指定，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
     - true: 自动支付
     - false: 手动支付
  description
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": null,
  "created_time": "1769850901972",
  "enterprise_project_id": "0",
  "id": "a66f645f-ca53-4fe6-95c7-415bffb52b30",
  "ip": "192.168.40.161",
  "name": "DRS-12352",
  "now_time": "1769869904969",
  "source_endpoint": {
    "db_instance_id": "7e1124d2-c876-43a5-b7e9-6c893b946fdd",
    "endpoint_type": "mysql",
    "ip": "192.168.38.23",
    "name": "test-ha-src-56-migration-instance1",
    "port": 3306,
    "user_name": "drsFull"
  },
  "status": "CONFIGURATION",
  "subscription_data_type": {
    "is_ddl_subscribed": true,
    "is_dml_subscribed": true
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000023",
  "error_msg": "program exception"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
