# DeleteClusterPort

删除集群模式端口。
> 由于端口可能被租户二次修改过，并用于其他业务,所以删除会有几个不同选项，具体查看参数说明。

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/port/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --id
    required    string    path    端口的id
  --type
    required    string    query    DELETE_DB 仅删除CPCS数据库中的记录，不删除elb资源。
    TRY_DELETE 当被删除的端口的wrong字段为false时，删除elb资源。不为false时仅删除数据库。
    FORCE_DELETE 删除cpcs数据库和elb资源
```

## 请求示例

```bash
hcloud CPCS DeleteClusterPort --cli-profile=profileName --project_id=value --cluster_id=value --id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  delete_tenant_resource
    string    删除资源结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "delete_tenant_resource": "true"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
