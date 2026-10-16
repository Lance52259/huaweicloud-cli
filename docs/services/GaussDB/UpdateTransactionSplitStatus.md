# UpdateTransactionSplitStatus

设置proxy事务拆分。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/transaction-split`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --proxy_id_list.[N]
    required    array<string>    body    实例的数据库代理列表，仅支持单proxy使用。
  --transaction_split
    required    string    body    开启/关闭事务拆分，取值范围是[ON/OFF]
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateTransactionSplitStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateTransactionSplitStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "proxy_id_list": [
      {}
    ],
    "transaction_split": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateTransactionSplitStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    工作流ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "11921bf5-f286-45ee-ab35-12a3d4084c57"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
