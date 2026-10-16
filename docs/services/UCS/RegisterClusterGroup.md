# RegisterClusterGroup

容器舰队创建API，生成容器舰队时可以选择关联的集群

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clustergroups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --metadata.name
    required    string    body    容器舰队名称
  --spec.clusterIds.[N]
    optional    array<string>    body    关联的集群id
  --spec.description
    optional    string    body    容器舰队描述信息
```

## 请求示例

1. 执行 `hcloud UCS RegisterClusterGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS RegisterClusterGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "metadata": {
      "name": "value"
    },
    "spec": {
      "clusterIds": [
        {}
      ],
      "description": "value"
    }
  }
}
```

```bash
hcloud UCS RegisterClusterGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  uid
    string    容器舰队的UID信息
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "uid": "6efb4a18-2fa4-11ee-ad1d-0255ac1001c4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
