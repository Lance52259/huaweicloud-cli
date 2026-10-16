# ExportAsset

批量导出资产
- 创建批量导出指定条件的资产的作业任务
- 最大支持100个应用和任务
- 一个用户同一时刻只能创建一个资产导出作业任务，没有Running状态的作业任务存在

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/assets/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --apps.[N].id
    optional    string    body    应用ID
  --tasks.[N].id
    optional    string    body    任务ID
```

## 请求示例

```bash
hcloud ROMA ExportAsset --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    资产导出作业的ID，可用于查询作业进度，获取导出作业进度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "ff8080814dbd65d7014dbe0d84db0013"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
