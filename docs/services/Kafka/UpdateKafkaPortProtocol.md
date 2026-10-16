# UpdateKafkaPortProtocol

修改Kafka的内网或者公网接入方式。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{engine}}/instances/{{instance_id}}/plain-ssl-switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    消息引擎。
  --instance_id
    required    string    path    实例ID。
  --enable
    required    boolean    body    - true：开启指定的接入方式。
    - false：关闭指定的接入方式。
  --protocol
    required    string    body    需要开启或者关闭的接入方式。
  --pass_word
    optional    string    body    首次开启SASL时，需要输入用户名的密码。
  --sasl_enabled_mechanisms.[N]
    optional    array<string>    body    开启SASL后使用的认证机制。仅在第一次开启SASL时传入生效。生效后再次传入无效。
    - PLAIN：简单的用户名密码校验。
    - SCRAM-SHA-512：用户凭证校验，安全性比PLAIN机制更高。
  --user_name
    optional    string    body    首次开启SASL时，需要输入用户名。
    实例创建后，关闭SASL并不会删除已经创建的用户，再次开启SASL时无需传入用户名，传入的用户名将无效。
```

## 请求示例

1. 执行 `hcloud Kafka UpdateKafkaPortProtocol --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka UpdateKafkaPortProtocol --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enable": true,
    "pass_word": "value",
    "protocol": "value",
    "sasl_enabled_mechanisms": [
      {}
    ],
    "user_name": "value"
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka UpdateKafkaPortProtocol --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    后台任务id。
  protocol
    string    开启或者关闭的Kafka接入方式。
  enable
    boolean    开启动作或者关闭动作。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable": true,
  "job_id": "ff8080828bdc0f64018bdcadfd8f00d7",
  "protocol": "private_sasl_ssl_enable"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
