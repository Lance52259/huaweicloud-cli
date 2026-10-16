# BatchStopBaremetalServers

根据给定的裸金属服务器ID列表，批量关闭裸金属服务器

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`POST 03 /v1/{{project_id}}/baremetalservers/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --os-stop.servers.[N].id
    required    string    body    裸金属服务器ID。可以从裸金属服务器控制台查询，或者通过调用7.3.4-查询裸金属服务器列表（OpenStack原生）API获取。
  --os-stop.type
    optional    string    body    关机类型：SOFT：普通关机（不生效）。HARD：强制关机（默认）。
```

## 请求示例

```bash
hcloud BMS BatchStopBaremetalServers --cli-profile=profileName --project_id=value --os-stop.servers.[N].id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
