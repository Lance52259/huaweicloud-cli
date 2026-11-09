# ShowQuotas

查询租户各类资源的使用情况，如Directconnect的使用量，虚拟接口的使用量等。

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/quotas`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    optional    array    query    支持过滤的配额类型：
    - physicalConnect:  物理连接direct_connect实例的配额和使用量
    - virtualInterface: 虚拟接口virtual-interface的配额和使用量
    - [connectGateway: 连接网关（用于关联GEIP）的配额和使用量](tag:hws)
    - [geip: 每租户可以关联GEIP的配额和使用量](tag:hws)
    - [globalDcGateway 专线全域接入网关的配额和使用量](tag:hws,hws_hk)
    - [peerLinkPerGdgw: 接入网关的关联连接的配额和使用量](tag:hws,hws_hk)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC ShowQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ShowQuotas --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "type": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC ShowQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  quotas.resources.[N].type
    string    配额类型
  quotas.resources.[N].quota
    integer    可用的配额数，-1 代表不受限制
  quotas.resources.[N].used
    integer    已使用的配额数量
  quotas.resources.[N].unit
    string    用量单位
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 300,
        "type": "physicalConnect",
        "used": 60
      }
    ]
  },
  "request_id": "7e41b3413985e7a1de1701fe09cc05c9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
