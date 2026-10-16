# CreateDliAgency

创建DLI委托

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/agency`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --roles.[N]
    required    array<string>    body    角色目前只支持，obs_adm、dis_adm、ctable_adm、vpc_netadm、smn_adm、te_admin
```

## 请求示例

1. 执行 `hcloud DLI CreateDliAgency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateDliAgency --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "roles": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateDliAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_cause": "审计日志的资源类型为job、template或cluster",
  "error_id": "CS.24002",
  "error_name": "AUDIT_LOG_RESOURCE_TYPE_ERROR",
  "error_suggestion": "请使用正确的资源类型",
  "error_time": 1574837373064
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
