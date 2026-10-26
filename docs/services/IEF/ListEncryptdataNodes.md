# ListEncryptdataNodes

获取加密数据绑定的边缘节点

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edm/encryptdatas/{{encryptdata_id}}/nodes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IEF ListEncryptdataNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListEncryptdataNodes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF ListEncryptdataNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
