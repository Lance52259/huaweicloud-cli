# RegisterDmsKafkaInstance

该接口用于注册DMS kafka实例。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/lts/dms/kafka-instance`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud LTS RegisterDmsKafkaInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS RegisterDmsKafkaInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "connect_info": {
      "pwd": "2222",
      "user_name": "111"
    },
    "instance_id": "3f4a92ff-7f65-489f-a36a-fadbaa332d06",
    "kafka_name": "kafka-wjyTest"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS RegisterDmsKafkaInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
