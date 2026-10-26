# ListPorts

查询端口列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/ports`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ip_address
    optional    string    query    ip地址。
  --is_used
    optional    boolean    query    是否被使用。
  --limit
    optional    integer    query    功能说明：每页返回的个数。取值范围：1~2000。默认值：2000。
  --marker
    optional    string    query    分页查询的起始资源ID。
  --subnet_id
    optional    string    query    子网ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListPorts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListPorts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ip_address": "value",
    "is_used": true,
    "limit": 1,
    "marker": "value",
    "subnet_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListPorts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ports.[N].id
    string    端口唯一标识。
  ports.[N].status
    string    私有ip状态。
  ports.[N].network_id
    string    端口所属网络的ID。
  ports.[N].device_id
    string    端口所属设备的Id。
  ports.[N].fixed_ips.[N].subnet_id
    string    所属子网ID。
  ports.[N].fixed_ips.[N].ip_address
    string    端口IP地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ports": [
    {
      "fixed_ips": [
        {
          "ip_address": "string",
          "subnet_id": "string"
        }
      ],
      "id": "string",
      "network_id": "string",
      "status": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
