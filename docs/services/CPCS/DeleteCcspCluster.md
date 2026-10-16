# DeleteCcspCluster

删除密码服务集群，即释放密码服务集群所有服务实例以及对应的VSM集群实例，并删除集群相关信息
> 只有当集群与任何应用都没有绑定关系的情况下，且处于“运行中”状态，且退订了集群中所有实例，方可进行集群删除操作，该操作不可恢复，请谨慎执行

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    密码服务集群ID
```

## 请求示例

```bash
hcloud CPCS DeleteCcspCluster --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_id
    string    集群ID
  job_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
  "job_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
