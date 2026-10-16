# StartReverseProtectionGroup

对保护组进行切换操作，可以将保护组的当前生产站点，从创建保护组时指定的生产站点切换到创建保护组时指定的容灾站点，也可以从创建保护组时指定的容灾站点切换到创建保护组时指定的生产站点。切换后，生产站点和容灾站点的数据仍然处于被保护状态，只是复制方向与操作之前相反。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST 03 /v1/{{project_id}}/server-groups/{{server_group_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group_id
    required    string    path    保护组的ID。
  --reverse-server-group.priority_station
    required    string    body    切换方向。target：表示从创建保护组时指定的生产站点切换到创建保护组时指定的容灾站点。source：表示从创建保护组时指定的容灾站点切换到创建保护组时指定的生产站点。
```

## 请求示例

```bash
hcloud SDRS StartReverseProtectionGroup --cli-profile=profileName --project_id=value --server_group_id=value --reverse-server-group.priority_station=value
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
  "job_id": "0000000062db92d70162db9d200f002d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
