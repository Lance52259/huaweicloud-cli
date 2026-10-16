# CreateFederationConnection

舰队开通联邦后，创建vpcep终端节点连接到联邦apiserver

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clustergroups/{{clustergroupid}}/connection`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clustergroupid
    required    string    path    舰队id
  --projectID
    required    string    body    项目id
  --subnetID
    required    string    body    子网的网络id，必须位于上述虚拟私有云中
  --vpcID
    required    string    body    虚拟私有云id，必须位于上述项目中
```

## 请求示例

1. 执行 `hcloud UCS CreateFederationConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateFederationConnection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "projectID": "value",
    "subnetID": "value",
    "vpcID": "value"
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

```bash
hcloud UCS CreateFederationConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    vpcep终端节点的id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "b8c9c1dc-b10f-4644-bc5f-e557efa63782s"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
