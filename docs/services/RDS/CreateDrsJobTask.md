# CreateDrsJobTask

创建drs同步任务

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/drs-job/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例id，源实例
  --database_list.[N]
    required    array<string>    body    数据库名称
  --drs_node_type
    required    string    body    Drs实例规格
  --source_user_name
    required    string    body    源实例用户账号
  --source_user_password
    required    string    body    源实例用户密码
  --target_instance_id
    required    string    body    目标实例id
  --target_user_name
    required    string    body    目标实例用户账号
  --target_user_password
    required    string    body    目标实例用户密码
  --enterprise_project_id
    optional    string    body    企业项目id
```

## 请求示例

1. 执行 `hcloud RDS CreateDrsJobTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateDrsJobTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database_list": [
      {}
    ],
    "drs_node_type": "value",
    "enterprise_project_id": "value",
    "source_user_name": "value",
    "source_user_password": "value",
    "target_instance_id": "value",
    "target_user_name": "value",
    "target_user_password": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS CreateDrsJobTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    参数解释：
    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
