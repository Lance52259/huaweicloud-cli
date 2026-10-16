# CreateMqsInstanceTopic

创建Topic。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --access_policy
    required    string    body    权限类型。
      - all：发布+订阅
      - pub：发布
      - sub：订阅
  --app_id
    required    string    body    集成应用key。
  --name
    required    string    body    topic名称，以字母开头，仅能包含数字,字母,下划线(_)，中划线（-）,长度3-200字符。
  --description
    optional    string    body    描述。长度0-1000字符。
  --partition
    optional    integer    body    topic分区数，设置消费的并发数。
    
    取值范围：1-50。
    
    默认值：3。
  --replication
    optional    integer    body    副本数，配置数据的可靠性。
    
    取值范围：1-3。
    
    默认值：3。
    
    > 体验版实例的副本数只能为1。
  --retention_time
    optional    integer    body    消息老化时间。默认值为72。取值范围1~720，单位小时。
  --sensitive_word
    optional    string    body    敏感字段。
    
    当有多个敏感字段时，敏感字段用符号“||”隔开。
  --sync_message_flush
    optional    boolean    body    是否使用同步落盘。默认值为false。同步落盘会导致性能降低。
  --sync_replication
    optional    boolean    body    是否开启同步复制，开启后，客户端生产消息时相应的也要设置acks=-1，否则不生效,默认关闭。
  --tag
    optional    string    body    权限类型对应的标签。
    
    当权限类型是all时，发布和订阅的标签用符号“&”隔开。
    
    当有多个标签时，标签用符号“||”隔开。
```

## 请求示例

1. 执行 `hcloud ROMA CreateMqsInstanceTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateMqsInstanceTopic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_policy": "value",
    "app_id": "value",
    "description": "value",
    "name": "value",
    "partition": 1,
    "replication": 1,
    "retention_time": 1,
    "sensitive_word": "value",
    "sync_message_flush": true,
    "sync_replication": true,
    "tag": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA CreateMqsInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    topic名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "topic-mqs-test"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
