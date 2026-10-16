# ListCceCluster

获取CCE集群列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/cce-clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud eiHealth ListCceCluster/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clusters.[N].id
    string    计算集群ID。
  clusters.[N].name
    string    计算集群名称。
  clusters.[N].status
    string    计算集群状态。
  clusters.[N].version
    string    计算集群版本。
  clusters.[N].flavor
    string    计算集群规格。
  clusters.[N].category
    string    计算集群类别。CCE代表CCE集群，Turbo代表CCE Turbo集群。
  count
    integer    CCE集群集群总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clusters": [
    {
      "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "name": "cluster_name",
      "status": "Available"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
