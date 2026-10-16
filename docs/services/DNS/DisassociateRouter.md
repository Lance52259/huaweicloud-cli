# DisassociateRouter

当您的内网域名创建完成后，可以通过调用此接口为内网域名解除已关联的VPC。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2/zones/{{zone_id}}/disassociaterouter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --zone_id
    required    string    path    **参数解释：**
    域名ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --router.router_id
    required    string    body    关联VPC的ID。
  --router.router_region
    optional    string    body    关联VPC所在的region。
  --router.status
    optional    string    body    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_DELETE：删除中
    - ERROR：失败
```

## 请求示例

1. 执行 `hcloud DNS DisassociateRouter --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS DisassociateRouter --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "router": {
      "router_id": "value",
      "router_region": "value",
      "status": "value"
    }
  },
  "path": {
    "zone_id": "value"
  }
}
```

```bash
hcloud DNS DisassociateRouter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  router_id
    string    **参数解释：**
    关联VPC的ID。
    **取值范围：**
    不涉及。
  router_region
    string    **参数解释：**
    关联VPC所在的region。
    **取值范围：**
    不涉及。
  status
    string    **参数解释：**
    关联VPC的状态。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "router_id": "f0791650-db8c-4a20-8a44-a06c6e24b15b",
  "router_region": "xx",
  "status": "PENDING_DELETE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
