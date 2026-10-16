# GetExternalNetwork

查询外部网络详情。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/external-networks/{{network_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --network_id
    required    string    path    外部网络 ID。
  --cloud_infra_id
    required    string    query    根据云资源池 ID过滤。
  --dvs_urn
    optional    string    query    DVS标识。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS GetExternalNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS GetExternalNetwork --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "network_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "dvs_urn": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS GetExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_infra_id": "READY",
  "create_time": "",
  "description": "aaaaaaa",
  "dvs_urn": null,
  "id": "30000000222",
  "is_ip_mac_bind": "",
  "name": "aaa",
  "network_type": "uplink",
  "pg_urn": "subnet_2deb",
  "port_type": "",
  "project_id": "",
  "region_id": null,
  "status": "active",
  "user_id": "",
  "vlan_id": "0",
  "vlan_range": "",
  "vpc_id": "admin"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
