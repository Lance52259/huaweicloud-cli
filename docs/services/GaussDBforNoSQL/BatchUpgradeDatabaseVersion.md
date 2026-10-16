# BatchUpgradeDatabaseVersion

批量升级数据库补丁版本。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/db-upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_ids.[N]
    required    array<string>    body    指定需要升级数据库补丁版本的实例ID列表。
    一次最多可传入10个实例ID，且为同一引擎的实例。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL BatchUpgradeDatabaseVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL BatchUpgradeDatabaseVersion --skeleton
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
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL BatchUpgradeDatabaseVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  upgrade_results.[N].job_id
    string    任务ID。仅当补丁版本升级任务提交成功时返回该字段。
  upgrade_results.[N].instance_id
    string    实例ID。
  upgrade_results.[N].error_code
    string    错误码。仅当补丁版本升级任务提交失败时返回该字段。
  upgrade_results.[N].error_message
    string    失败原因。仅当补丁版本升级任务提交失败时返回该字段。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "upgrade_results": [
    {
      "instance_id": "046287aae57843b1a7bc61b7a8812f41in13",
      "job_id": "e4616470-733d-41de-a9b0-a260709293d3"
    },
    {
      "error_code": "DBS.200011",
      "error_message": "The status of DB instance  does not allow the operation.",
      "instance_id": "3d1e04f49efa473a8c7eaf07ed7ff870in13"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
