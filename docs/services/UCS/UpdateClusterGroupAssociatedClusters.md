# UpdateClusterGroupAssociatedClusters

向容器舰队中添加集群，同批次可以添加一个或多个集群，该接口无法清空或减少管理的集群。

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/clustergroups/{{clustergroupid}}/associatedclusters`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clustergroupid
    required    string    path    容器舰队ID
  --clusterIds.[N]
    optional    array<string>    body    更新容器舰队关联集群信息。
```

## 请求示例

1. 执行 `hcloud UCS UpdateClusterGroupAssociatedClusters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS UpdateClusterGroupAssociatedClusters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "clusterIds": [
      {}
    ]
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

```bash
hcloud UCS UpdateClusterGroupAssociatedClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
