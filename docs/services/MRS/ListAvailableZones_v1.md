# ListAvailableZones

在创建集群时，需要配置实例所在的可用区ID，可通过该接口查询可用区的ID。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{region_id}}/available-zones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --region_id
    required    string    path    区域id，例如cn-north-4
  --scope
    optional    string    query    可用区范围
```

## 请求示例

```bash
hcloud MRS ListAvailableZones/v1 --cli-profile=profileName --region_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  available_zones.[N].id
    string    可用区编码
  available_zones.[N].az_code
    string    可用区编码
  available_zones.[N].az_name
    string    可用区名称
  available_zones.[N].az_id
    string    可用区id
  available_zones.[N].status
    string    可用区状态
  available_zones.[N].region_id
    string    区域id
  available_zones.[N].az_group_id
    string    可用区分组id
  available_zones.[N].az_type
    string    当前AZ的类型
    Core 核心
    Satellite 卫星
    Dedicated 专属
    Virtual 虚拟
    Edge 边缘
    EdgeCental 中心边缘
    Hybrid 混合云
  available_zones.[N].az_tags.mode
    string    可用区计费模式，分为专属dedicated和共享shard
  available_zones.[N].az_tags.alias
    string    az的别名
  available_zones.[N].az_tags.public_border_group
    string    所属group。默认为”center”
  available_zones.[N].az_category
    integer    当前可用区的类型，包括：
    - 0: 大云主可用区
    - 21: 本地可用区
    - 41: 边缘可用区
  available_zones.[N].charge_policy
    string    当前可用区的销售策略，包括：
    - charge: 计费
    - notCharge: 非计费
  default_az_code
    string    默认可用区编码
  support_physical_az_group
    boolean    支持的物理可用区分组
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_zones": [
    {
      "az_code": "cn-north-7a",
      "az_group_id": "",
      "az_id": "8c90c2a4e2594c0782faa6b205afeca7",
      "az_name": "可用区1",
      "az_tags": {
        "alias": null,
        "mode": null,
        "public_border_group": "center"
      },
      "az_type": "Dedicated",
      "id": "cn-north-7a",
      "region_id": "cn-north-7",
      "status": "Running"
    },
    {
      "az_code": "cn-north-7b",
      "az_id": "d539378ec1314c85b76fefa3f7071458",
      "az_name": "可用区2",
      "az_tags": {
        "alias": null,
        "mode": null,
        "public_border_group": "center"
      },
      "az_type": "Dedicated",
      "id": "cn-north-7b",
      "region_id": "cn-north-7",
      "status": "Running"
    },
    {
      "az_code": "cn-north-7c",
      "az_id": "9f1c5806706d4c1fb0eb72f0a9b18c77",
      "az_name": "可用区3",
      "az_tags": {
        "alias": null,
        "mode": null,
        "public_border_group": "center"
      },
      "az_type": "Dedicated",
      "id": "cn-north-7c",
      "region_id": "cn-north-7",
      "status": "Running"
    }
  ],
  "default_az_code": "cn-north-7a",
  "support_physical_az_group": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
