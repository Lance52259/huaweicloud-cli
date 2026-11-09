# DeleteProcess

查杀会话。支持按照用户、数据库、会话列表查杀会话，三个条件至少指定一个。
目前仅支持MySQL实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/instances/{{instance_id}}/process`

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
  --db_user_id
    required    string    body    数据库用户ID
  --database
    optional    string    body    数据库名称
  --process_ids.[N]
    optional    array<string>    body    会话ID列表。process_ids、user、database至少指定一个参数。
  --user
    optional    string    body    用户
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS DeleteProcess --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS DeleteProcess --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "database": "string",
    "db_user_id": "string",
    "process_ids": [
      {}
    ],
    "user": "string"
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
hcloud DAS DeleteProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
