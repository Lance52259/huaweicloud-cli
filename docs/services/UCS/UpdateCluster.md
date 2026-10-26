# UpdateCluster

更新集群。当前仅允许更新附着集群和本地集群的国家/城市，允许更新多云集群的工作节点个数。

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/clusters/{{clusterid}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud UCS UpdateCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS UpdateCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UCS UpdateCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
