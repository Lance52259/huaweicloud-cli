# ListMarketplaceEngineProducts

查询云市场引擎商品列表。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/business-partner/{{bp_domain_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --bp_domain_id
    required    string    path    服务商ID。
  --engine_id
    optional    string    query    按照引擎ID查询。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud RDS ListMarketplaceEngineProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListMarketplaceEngineProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "bp_domain_id": "value",
    "project_id": "value"
  },
  "query": {
    "engine_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RDS ListMarketplaceEngineProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "marketplace_engine_products": [
    {
      "agreements": [
        {
          "id": "EUA-e9e6d241-2f76-43d0-a875-41e08e99687",
          "language": "en_US",
          "name": "Microsoft SQL Server 2019 Entprise Market Product Service Agreement",
          "provision_url": "https://www.huaweicloud.com/intl/en-us/declaration/ppua.html",
          "version": "V0002"
        }
      ],
      "bp_domain_id": "83daad92429b4c0baf84883cfd01292f",
      "bp_name": "深圳市伊登软件有限公司",
      "engine_id": "b832c9cf-ba23-11eb-b4c3-6c4b90b9e8cc",
      "engine_version": "2019_WEB",
      "image_id": "3ba463ca-a09c-44eb-9e67-7de7b91ffc2e",
      "instance_mode": "All",
      "product_id": "OFFI1070157414620106752",
      "spec_code": "d941aa2f-ebf9-48cd-b77f-19f5e6c25fd4",
      "user_license_agreement": "https://marketplace.huaweicloud.com/end-user-license-agreement/3a33d9f9-c02d-440d-aff0-2e1c432918ee/?Microsoft+SQL+Server+2019+web%E7%89%88_v2"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
