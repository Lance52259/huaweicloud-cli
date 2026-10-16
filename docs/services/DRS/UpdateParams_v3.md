# UpdateParams

修改数据库参数。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/{{job_id}}/params`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --job_id
    required    string    path    任务ID
  --group
    required    string    body    参数分组
  --params.[N].key
    required    string    body    数据库参数名
  --params.[N].target_value
    required    string    body    目标数据库参数值
```

## 请求示例

1. 执行 `hcloud DRS UpdateParams/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS UpdateParams/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "group": "value",
    "params": [
      {
        "key": "value",
        "target_value": "value"
      }
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS UpdateParams/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  success
    boolean    修改参数是否成功
  should_restart
    string    是否需要重启
  error_code
    string    错误码
  error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "should_restart": "false",
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
