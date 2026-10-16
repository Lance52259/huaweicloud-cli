# ListProducts

查询产品列表，不同角色查看到不同的产品列表。
1. 根据参数查询指定的服务。
2. 处于草稿状态的服务只有创建人才能查看；
3. 运营管理员创建并发布全部可见的服务，所有用户都能查看；
4. 运营管理员创建并发布部分可见的服务，只有运营管理员以及可见范围内的租户可见；
5. 租户侧创建并发布全部可见的服务，只有该租户侧所有用户能查看；
6. 租户侧创建并发布部分可见的服务，只有该租户侧可见范围内的用户能查看


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/product/v3.0/products`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --limit
    required    string    query    页数。兼容老版本limit范围0~1000，但是limit过大时存在性能问题， 建议limit使用100。
  --start
    required    string    query    页码。范围1~1000
  --catalog_id
    optional    string    query    目录ID。
  --is_dafault
    optional    string    query    是否默认服务, true:默认服务，false:非默认服务。
  --name
    optional    string    query    产品名称。
  --online_vdc_id
    optional    string    query    Online vdc id。
  --project_id
    optional    string    query    The Project ID。
  --region_id
    optional    string    query    产品所属的regionId。
  --service_type
    optional    string    query    服务类型，服务接入时自定义，例如ecs、evs。
  --service_vendor
    optional    string    query    服务厂商。
  --status
    optional    string    query    状态：草稿（draft）、未发布（unpublish）、发布（publish）、上线（online）、下线（offline）。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "catalog_id": "value",
    "is_dafault": "value",
    "limit": "value",
    "name": "value",
    "online_vdc_id": "value",
    "project_id": "value",
    "region_id": "value",
    "service_type": "value",
    "service_vendor": "value",
    "start": "value",
    "status": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "products": [
    {
      "approval": null,
      "catalog_id": "1",
      "create_time": 1517266516000,
      "create_user_id": "da9e4a4abb09495387bbab47b1b1eac4",
      "create_vdc_id": "all",
      "deletable_status": "normal",
      "description": "{\"zh_CN\":\"description\",\"en_US\":\"description\"}",
      "icon_id": "defaulticonecs",
      "is_default": false,
      "name": "{\"en_US\":\"ecs product2\",\"zh_CN\":\"ecs product2\"}",
      "online_scope": "[{\"vdcName\":\"xq1227\",\"vdcId\":\"70fb761d-7f70-4f25-9172-6cc42ee5f90c\"},{\"vdcName\":\"gmpvdc\",\"vdcId\":\"756a2739-dbe5-4249-a317-d3c2aa2fae90\"},{\"vdcName\":\"dhxvdc\",\"vdcId\":\"f7ecc57f-5cec-420d-821f-9ae46223e1df\"}]",
      "online_status": "offline",
      "params": "{\"a\":\"111\",\"b\":\"222\"}",
      "price": null,
      "product_id": "0401c42c667e4c4cbafa57d7ad19bfab",
      "publish_scope": "[{\"vdcName\":\"xq1227\",\"vdcId\":\"70fb761d-7f70-4f25-9172-6cc42ee5f90c\"},{\"vdcName\":\"gmpvdc\",\"vdcId\":\"756a2739-dbe5-4249-a317-d3c2aa2fae90\"},{\"vdcName\":\"dhxvdc\",\"vdcId\":\"f7ecc57f-5cec-420d-821f-9ae46223e1df\"}]",
      "publish_status": "partial_publish",
      "region_id": "region1",
      "service_type": "ecs"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
