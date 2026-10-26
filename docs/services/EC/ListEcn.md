# ListEcn

查询租户的企业连接网络列表

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID
  --enterprise_project_id.[N]
    optional    array<string>    query    企业项目id
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    marker标识，请求此marker之后的数据
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EC ListEcn --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC ListEcn --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EC ListEcn --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise_connect_networks": [
    {
      "area_id": "china",
      "bandwidth_size": 10,
      "bind_ieg_count": 0,
      "created_at": "2023-07-11T09:28:08.413Z",
      "description": null,
      "domain_id": "b3c2764feb9645b395cdf899169f86fc",
      "ecn_asn": 65510,
      "enterprise_project_id": "0",
      "enterprise_router_ids": [],
      "frozen_effect": 0,
      "hub_enable": false,
      "id": "6804f4b1-1913-4363-8b77-68c6124879f3",
      "ieg_asn": 65520,
      "name": "ecn-9be2",
      "order_id": "CS2307111727FDL2F",
      "product_id": "OFFI862244144165830656",
      "project_id": "4719047425034edc848b98781092d16c",
      "region_id": null,
      "status": "NORMAL",
      "type": "professional",
      "updated_at": "2023-07-11T09:28:08.413Z",
      "virtual_private_cloud_ids": [],
      "vni": 5037
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "2023-04-11T02:44:31.856Z"
  },
  "total_count": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
