# ShowQuotas

查询租户各类资源的使用情况，如Directconnect的使用量，虚拟接口的使用量等。

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type.[N]
    optional    array<string>    query    支持过滤的配额类型：
    - physicalConnect:  物理连接direct_connect实例的配额和使用量
    - virtualInterface: 虚拟接口virtual-interface的配额和使用量
    - [connectGateway: 连接网关（用于关联GEIP）的配额和使用量](tag:hws)
    - [geip: 每租户可以关联GEIP的配额和使用量](tag:hws)
    - [globalDcGateway 专线全域接入网关的配额和使用量](tag:hws,hws_hk)
    - [peerLinkPerGdgw: 接入网关的关联连接的配额和使用量](tag:hws,hws_hk)
```

## 请求示例

1. 执行 `hcloud DC ShowQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ShowQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "type.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud DC ShowQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
