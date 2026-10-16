# SyncUserJdbcDriver

同步驱动文件。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/jobs/{{job_id}}/update-driver`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --driver_name
    required    string    body    JDBC驱动文件名称，name的长度5-64，结尾以.jar结尾。
  --driver_type
    required    string    body    指定待同步的驱动文件类型。取值范围：
    - db2：DB2 for LUW
    - informix：Informix
```

## 请求示例

1. 执行 `hcloud DRS SyncUserJdbcDriver/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS SyncUserJdbcDriver/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "driver_name": "value",
    "driver_type": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS SyncUserJdbcDriver/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    空响应体。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
