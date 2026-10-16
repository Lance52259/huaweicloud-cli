# BatchDeleteProtectedInstances

典型场景：没有特殊操作场景
接口功能：批量删除保护实例。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/protected-instances/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --protected_instances.[N].id
    required    string    body    资源ID
  --delete_target_eip
    optional    boolean    body    是否删除容灾站点弹性IP，默认值为false。
  --delete_target_server
    optional    boolean    body    是否删除容灾站点服务器，默认值为false。
```

## 请求示例

```bash
hcloud SDRS BatchDeleteProtectedInstances --cli-profile=profileName --project_id=value --protected_instances.[N].id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "0000000062db92d70162db9d200f00bb"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "SDRS.1362",
    "message": "Number of servers exceeds the upper limit"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
