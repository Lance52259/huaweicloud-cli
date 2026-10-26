# CreateP2PSiteNetwork

创建P2P类型的分支网络。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/dcaas/p2p-site-networks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --p2p_site_network
    required    object    body    -
  --p2p_site_network.name
    required    string    body    实例名称。
  --p2p_site_network.sites.[N]
    required    object    body    端到端（P2P）类型分支网络连接的两个端点定义，长度固定为2的数组。
  --p2p_site_network.sites.[N].gateway_id
    required    string    body    网关的ID。
  --p2p_site_network.sites.[N].gateway_type
    required    string    body    网关的类型。GDGW：全球接入网关。
  --p2p_site_network.sites.[N].project_id
    required    string    body    实例所属项目ID。
  --p2p_site_network.sites.[N].region_id
    required    string    body    RegionID。
  --p2p_site_network.description
    optional    string    body    实例描述。不支持 <>。
  --p2p_site_network.enterprise_project_id
    optional    string    body    实例所属企业项目ID。
  --p2p_site_network.tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --p2p_site_network.tags.[N].value
    optional    string    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateP2PSiteNetwork/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateP2PSiteNetwork/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "p2p_site_network": {
      "description": "value",
      "enterprise_project_id": "value",
      "name": "value",
      "sites": [
        {
          "gateway_id": "value",
          "gateway_type": "value",
          "project_id": "value",
          "region_id": "value"
        }
      ],
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CreateP2PSiteNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "site_network": {
    "apply_policy_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "connections": [],
    "created_at": "2023-10-09T10:15:32.134Z",
    "description": "description",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "state": "CREATING",
    "topology": "p2p",
    "updated_at": "2023-10-09T10:15:32.134Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
