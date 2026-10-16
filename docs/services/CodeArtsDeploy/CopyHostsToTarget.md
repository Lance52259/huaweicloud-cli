# CopyHostsToTarget

批量复制主机至目标主机集群。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v1/resources/host-groups/{{group_id}}/hosts/replication`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    源主机集群id
  --host_uuids.[N]
    required    array<string>    body    主机id列表
  --target_group_id
    required    string    body    目标主机集群id
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy CopyHostsToTarget --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy CopyHostsToTarget --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "host_uuids": [
      {}
    ],
    "target_group_id": "value"
  },
  "path": {
    "group_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy CopyHostsToTarget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  result
    boolean    返回结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true,
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
