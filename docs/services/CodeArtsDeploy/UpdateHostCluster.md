# UpdateHostCluster

编辑主机集群。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v1/resources/host-groups/{{group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    主机集群id
  --name
    required    string    body    主机集群名称
  --ansible_type
    optional    integer    body    是否切换新系统支持，1：是 0：否
  --description
    optional    string    body    主机集群描述
  --slave_cluster_id
    optional    string    body    slave集群id，默认为null时使用八爪鱼slave集群，用户自定义slave时为slave集群id
  --slave_resource_type
    optional    string    body    资源池类型，self-hosted 自托管资源池，exclusive 独享资源池
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy UpdateHostCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy UpdateHostCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ansible_type": 0,
    "description": "description",
    "name": "name",
    "slave_cluster_id": "1ae4af51177d4687b8812fa82c74cc09",
    "slave_resource_type": "self-hosted"
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy UpdateHostCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  id
    string    主机集群id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "f8421b5e91684258afc1d92ec46f67a2",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
