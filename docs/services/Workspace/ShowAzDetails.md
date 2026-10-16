# ShowAzDetails

该接口用于查询云桌面支持的可用分区列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/availability-zones/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone_id
    required    string    query    可用分区ID。
```

## 请求示例

```bash
hcloud Workspace ShowAzDetails --cli-profile=profileName --project_id=value --availability_zone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    对应CMDB的region数据中的'zoneCode'字段。
  region_id
    string    对应CMDB的region数据中的'regionCode'字段。
  type
    string    当前AZ的类型:
    - Edge: 边缘云
    - Workspace：华为云
  display_name
    string    英文名。
  status
    string    状态。
  sold_out.products.[N]
    array<string>    售罄产品ID列表。
  product_ids.[N]
    array<string>    参品Id集。
  mode
    string    计费模式，专属 / 共享。
  alias
    string    az的别名(中文、数字、字母、下划线、中划线，最大128字节)。
  public_border_group
    string    EIP所属的group。
  category
    integer    分类的Id: 
    - 0: default
    - 21: HomeZone
    - 41: IES
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alias": "string",
  "category": 0,
  "display_name": "string",
  "id": "string",
  "mode": "string",
  "product_ids": [
    "string"
  ],
  "public_border_group": "string",
  "region_id": "string",
  "sold_out": {
    "products": [
      "string"
    ]
  },
  "status": "string",
  "type": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
