# UpdateTopicAccessPolicy

设置用户权限。

Kafka实例开启SASL功能时，才支持多用户管理的功能。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/topics/accesspolicy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --topics.[N].name
    required    string    body    Topic名称。
  --topics.[N].policies.[N].access_policy
    optional    string    body    权限类型。
    - all：拥有发布、订阅权限;
    - pub：拥有发布权限;
    - sub：拥有订阅权限。
    
    设置用户权限时，为必选参数。
  --topics.[N].policies.[N].user_name
    optional    string    body    用户名称。
    
    设置用户权限时，为必选参数。
```

## 请求示例

1. 执行 `hcloud Kafka UpdateTopicAccessPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka UpdateTopicAccessPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "topics": [
      {
        "name": "value",
        "policies": [
          {
            "access_policy": "value",
            "user_name": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka UpdateTopicAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    后台任务ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "8a2c259182ab0e9d0182ab1882560010"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
