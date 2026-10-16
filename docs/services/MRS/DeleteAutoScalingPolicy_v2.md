# DeleteAutoScalingPolicy

删除弹性伸缩策略。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/autoscaling-policy/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。
  --node_group_name
    required    string    body    节点组名称。如果resource_pool_name为default，则删除节点组维度的弹性伸缩策略。如果resource_pool_name不为default，则在该节点组下删除对应资源池维度的策略。
  --resource_pool_name
    required    string    body    资源池名称。当集群版本不支持按指定资源池进行弹性伸缩时，需要填写为default资源池。不为default时删除指定资源池维度的弹性伸缩策略。
```

## 请求示例

```bash
hcloud MRS DeleteAutoScalingPolicy/v2 --cli-profile=profileName --project_id=value --cluster_id=value --node_group_name=value --resource_pool_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
