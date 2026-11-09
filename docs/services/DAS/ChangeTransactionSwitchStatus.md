# ChangeTransactionSwitchStatus

开启/关闭历史事务开关，仅支持MySQL引擎，并且依赖开启全量SQL或者慢SQL功能

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/transaction/switch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID
  --datastore_type
    required    string    body    数据库类型。仅支持MySQL
  --switch_status
    required    string    body    开关状态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ChangeTransactionSwitchStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ChangeTransactionSwitchStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "datastore_type": "MySQL",
    "switch_status": "Enabled"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ChangeTransactionSwitchStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  switch_status
    string    开关状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "switch_status": "Enabled"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
