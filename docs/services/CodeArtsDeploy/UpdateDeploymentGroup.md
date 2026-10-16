# UpdateDeploymentGroup

根据主机集群id修改主机集群信息。该接口于2024年9月30日后不再维护。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v2/host-groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    主机集群id
  --name
    required    string    body    主机集群名
  --auto_connection_test_switch
    optional    integer    body    自动测试功能已下架，该字段已失效
  --description
    optional    string    body    描述
  --slave_cluster_id
    optional    string    body    自定义slave资源池id
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy UpdateDeploymentGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy UpdateDeploymentGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_connection_test_switch": 1,
    "description": "value",
    "name": "value",
    "slave_cluster_id": "value"
  },
  "path": {
    "group_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy UpdateDeploymentGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_id
    string    主机集群id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_id": "f3938bd63e354d2bb9d9cf7b5dc3bf95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
