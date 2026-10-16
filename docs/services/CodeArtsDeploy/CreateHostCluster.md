# CreateHostCluster

在项目下新建主机集群。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v1/resources/host-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --is_proxy_mode
    required    integer    body    主机集群是否为代理机接入模式， 1：是 0：否
  --name
    required    string    body    主机集群名
  --os
    required    string    body    操作系统：windows|linux
  --project_id
    required    string    body    项目id
  --description
    optional    string    body    描述
  --slave_cluster_id
    optional    string    body    slave集群id，默认为null时使用默认slave集群，用户自定义slave时为slave集群id
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy CreateHostCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy CreateHostCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "is_proxy_mode": 1,
    "name": "value",
    "os": "value",
    "project_id": "value",
    "slave_cluster_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy CreateHostCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    主机集群id
  status
    string    请求成功失败状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "f3938bd63e354d2bb9d9cf7b5dc3bf95",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
