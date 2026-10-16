# RegisterDmsKafkaInstance

该接口用于注册DMS kafka实例。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/lts/dms/kafka-instance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    body    kafka ID
  --kafka_name
    required    string    body    kafka 名称
  --connect_info.pwd
    optional    string    body    密码
  --connect_info.user_name
    optional    string    body    账号
```

## 请求示例

1. 执行 `hcloud LTS RegisterDmsKafkaInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS RegisterDmsKafkaInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "connect_info": {
      "pwd": "value",
      "user_name": "value"
    },
    "instance_id": "value",
    "kafka_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS RegisterDmsKafkaInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "3f4a92ff-7f65-489f-a36a-fadbaaxxxxx6"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.1719",
  "error_msg": "kafka user or password wrong"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
