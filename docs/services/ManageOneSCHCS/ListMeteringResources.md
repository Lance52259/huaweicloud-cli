# ListMeteringResources

查询资源信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/metering/v3.0/metering-unit/resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --domain_id
    optional    string    body    Tenant ID。
  --limit
    optional    integer    body    限制每页显示的条目数量，取值范围：1-100。
  --meter_unit_id
    optional    string    body    计量单元ID。
  --region_code
    optional    string    body    区域。
  --res_set_id
    optional    string    body    资源空间ID。
  --resource_name
    optional    string    body    资源名称。
  --resource_type
    optional    string    body    资源类型。
  --start
    optional    integer    body    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
  --vdc_id
    optional    string    body    VDC ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListMeteringResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListMeteringResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain_id": "value",
    "limit": 1,
    "meter_unit_id": "value",
    "region_code": "value",
    "res_set_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "start": 1,
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListMeteringResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "allocate_type": "auto",
      "meter_unit_id": "-1",
      "meter_unit_name": "",
      "region_id": "cn-global-137",
      "region_name": "shenzhen137",
      "res_set_id": "123",
      "res_set_name": "abc",
      "resource_id": "3777baf4-77be-44cc-b13a-a0c22bf087ce",
      "resource_name": "name123",
      "resource_type": "hws.resource.type.volume",
      "resource_type_name": "EVS",
      "vdc_id": "f3a44f11-b069-4385-8a27-022d6d48f93f",
      "vdc_name": "vdc1"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
