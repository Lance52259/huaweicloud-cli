# StartFailoverProtectionGroup

当保护组的生产站点发生故障时，将保护组的生产站点切到当前的容灾站点，即另一端AZ，启用当前容灾站点的云硬盘以及云服务器等资源。
故障切换完成之后，保护组的当前生产站点变成故障切换发生之前的容灾站点，且生产站点和容灾站点之间的数据已停止保护，必须调用5.4.6-保护组开启保护/重保护接口成功后，两端的数据才会重新被保护。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST 02 /v1/{{project_id}}/server-groups/{{server_group_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group_id
    required    string    path    保护组的ID。
  --failover-server-group
    required    object    body    标识保护组故障切换操作。该参数目前默认值为空。
```

## 请求示例

1. 执行 `hcloud SDRS StartFailoverProtectionGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS StartFailoverProtectionGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "failover-server-group": "value"
  },
  "path": {
    "project_id": "value",
    "server_group_id": "value"
  }
}
```

```bash
hcloud SDRS StartFailoverProtectionGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "ff8080826adfae02016ae2d123fc05ed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
