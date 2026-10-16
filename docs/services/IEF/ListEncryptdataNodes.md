# ListEncryptdataNodes

获取加密数据绑定的边缘节点

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edm/encryptdatas/{{encryptdata_id}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --encryptdata_id
    required    string    path    加密数据ID
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
```

## 请求示例

1. 执行 `hcloud IEF ListEncryptdataNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListEncryptdataNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "encryptdata_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud IEF ListEncryptdataNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    绑定的边缘节点总数
  nodes.[N].id
    string    边缘节点ID
  nodes.[N].state
    string    边缘节点状态
  nodes.[N].name
    string    边缘节点名称
  nodes.[N].host_name
    string    边缘节点主机名
  nodes.[N].host_ips.[N]
    array<string>    边缘节点主机IP地址列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "nodes": [
    {
      "host_ips": [
        "192.168.0.218"
      ],
      "host_name": "Euler",
      "id": "4bd068db-cd56-4275-877a-011568efdc06",
      "name": "atlas500-npu-001",
      "state": "FAIL"
    },
    {
      "host_ips": [
        "192.168.0.218"
      ],
      "host_name": "Euler",
      "id": "7c80120e-b160-4c0f-9772-9b3106b31793",
      "name": "6914npu",
      "state": "FAIL"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
