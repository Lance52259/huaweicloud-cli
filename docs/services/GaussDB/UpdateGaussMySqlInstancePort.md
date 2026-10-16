# UpdateGaussMySqlInstancePort

修改实例数据库端口。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/port`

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
    required    string    path    租户在某一project下的实例ID。
  --port
    required    integer    body    端口号。
    
    TaurusDB端口号范围：大于等于1024，小于等于65535，不包含端口5342-5345、12017、20000、20201、20202、33062。
```

## 请求示例

```bash
hcloud GaussDB UpdateGaussMySqlInstancePort --cli-profile=profileName --project_id=value --instance_id=value --port=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "e0fbbfc8-1ac4-4721-b9e9-7dd685c5bdd7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
