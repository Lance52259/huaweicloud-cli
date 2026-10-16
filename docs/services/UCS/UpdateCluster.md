# UpdateCluster

更新集群。当前仅允许更新附着集群和本地集群的国家/城市，允许更新多云集群的工作节点个数。

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/clusters/{{clusterid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterid
    required    string    path    集群ID
  --apiVersion
    required    string    body    API版本，固定值“v1”，该值不可修改。
  --kind
    required    string    body    API类型，固定值“Cluster”，该值不可修改。
  --metadata.annotations
    optional    object    body    集群标注
  --spec.city
    optional    string    body    集群所在城市信息
  --spec.country
    optional    string    body    集群所在国家信息
```

## 请求示例

1. 执行 `hcloud UCS UpdateCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS UpdateCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "metadata": {
      "annotations": "value"
    },
    "spec": {
      "city": "value",
      "country": "value"
    }
  },
  "path": {
    "clusterid": "value"
  }
}
```

```bash
hcloud UCS UpdateCluster --cli-profile=profileName --cli-jsonInput=request.json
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
