# ApplyConfigurationToInstances

将参数模板应用到实例，可以指定一个或多个实例。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3.1/{{project_id}}/configurations/{{config_id}}/apply`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    参数模板ID。
  --instance_ids.[N]
    required    array<string>    body    实例ID列表对象。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ApplyConfigurationToInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ApplyConfigurationToInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ApplyConfigurationToInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    应用参数模板的异步任务ID。
  success
    boolean    应用参数模板任务是否提交成功。
    - 取值为“true”，表示任务提交成功。
    - 取值为“false”，表示任务提交失败。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "463b4b58-d0e8-4e2b-9560-5dea4552fde9",
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
