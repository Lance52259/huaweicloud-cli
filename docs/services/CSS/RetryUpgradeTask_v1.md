# RetryUpgradeTask

由于升级过程时间较长，可能由于网络等原因导致升级失败，可以通过该接口重试该任务或终止该任务的影响。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/upgrade/{{action_id}}/retry`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action_id
    required    string    path    待重试的任务ID。
  --cluster_id
    required    string    path    待重试的集群ID。
  --retry_mode
    optional    string    query    当该参数不为空时，终止该任务的影响。当前仅支持abort。
```

## 请求示例

```bash
hcloud CSS RetryUpgradeTask/v1 --cli-profile=profileName --project_id=value --action_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
