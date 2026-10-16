# RestartGaussMySqlNode

节点重启。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/restart`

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
  --node_id
    required    string    path    节点ID。
  --delay
    optional    boolean    body    实例节点是否延迟重启。默认false，立即重启。
    
    - true: 延迟重启，实例节点将在运维时间窗内自动重启。
    - false: 立即重启。
```

## 请求示例

1. 执行 `hcloud GaussDB RestartGaussMySqlNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB RestartGaussMySqlNode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "delay": true
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB RestartGaussMySqlNode --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "d5169969-e391-482a-9755-042b2d83ed17"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
