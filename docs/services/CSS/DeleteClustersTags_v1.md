# DeleteClustersTags

此接口用于删除集群标签。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`DELETE /v1.0/{{project_id}}/{{resource_type}}/{{cluster_id}}/tags/{{key}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定删除标签的集群ID。
  --key
    required    string    path    需要删除的标签名。如果标签名为中文需要经过url编码再调用该接口。
  --resource_type
    required    string    path    资源类型，当前固定值为“css-cluster”，表示是集群类型。
```

## 请求示例

```bash
hcloud CSS DeleteClustersTags/v1 --cli-profile=profileName --project_id=value --cluster_id=value --key=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
