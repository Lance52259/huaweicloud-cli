# StopCluster

停止集群接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`POST 02 /v1.1/{{project_id}}/clusters/{{cluster_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --stop.stopMode
    required    string    body    关机类型：
    - IMMEDIATELY：立即关机。
    - GRACEFULLY：优雅关机。
  --stop.delayTime
    optional    integer    body    关机时延，仅在stopMode为“GRACEFULLY”生效，单位：秒。该值为-1时，表示等待所有作业完成，并停止接受新作业。该值为大于0的任意值表示等待该时长后关机，并停止接受新作业。
```

## 请求示例

```bash
hcloud CDM StopCluster --cli-profile=profileName --project_id=value --cluster_id=value --stop.stopMode=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobId.[N]
    array<string>    作业ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobId": [
    "ff8080815e59d92d015e5b27ccb0004d"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
