# GetExternalNetwork

查询外部网络详情。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/external-networks/{{network_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS GetExternalNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS GetExternalNetwork --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS GetExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
