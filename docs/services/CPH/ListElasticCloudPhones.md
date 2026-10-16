# ListElasticCloudPhones

分页查询弹性云手机实例，弹性云手机实例列表按照创建时间进行降序排列。分页查询可以指定marker以及limit。如果不存在弹性云手机实例，则返回空列表。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/elastic-cloud-phones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --freezed
    optional    boolean    query    弹性云手机实例是否已冻结。不填：不过滤该条件；true：返回已冻结实例；false：返回未冻结实例。
  --id
    optional    string    query    弹性云手机实例唯一标识。
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --marker
    optional    string    query    分页标记。从marker指定的下一条数据开始查询。
  --model_name
    optional    string    query    弹性云手机实例规格名称，支持模糊查询。
  --name
    optional    string    query    弹性云手机实例名称，支持模糊查询。
  --status
    optional    array<string>    query    弹性云手机实例状态。支持多值查询过滤。
    取值范围：
    CREATING、RUNNING、ERROR、STARTING、STOPPING、STOPPED、REBOOTING、REBOOT_FAILED、RESETTING、RESET_FAILED、DELETING、DELETE_FAILED、REIMAGING、REIMAGE_FAILED
  --tags
    optional    string    query    查询tag字段中包含该值的弹性云手机实例。例如：tags=tag_key=tag_value。
```

## 请求示例

1. 执行 `hcloud CPH ListElasticCloudPhones --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListElasticCloudPhones --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "freezed": true,
    "id": "value",
    "limit": 1,
    "marker": "value",
    "model_name": "value",
    "name": "value",
    "status": [
      "value1"
    ],
    "tags": "value"
  }
}
```

```bash
hcloud CPH ListElasticCloudPhones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  count
    integer    实例总数。
  elastic_cloud_phones.[N].name
    string    云手机实例名称，不超过65个字符
  elastic_cloud_phones.[N].id
    string    云手机实例唯一标识，不超过36个字节
  elastic_cloud_phones.[N].model_name
    string    云手机实例规格名称，不超过64个字节
  elastic_cloud_phones.[N].keypair_name
    string    连接云手机实例所使用的密钥对的名称，不超过64个字节。
  elastic_cloud_phones.[N].image_id
    string    云手机实例镜像ID，不超过36个字节。
  elastic_cloud_phones.[N].image_name
    string    云手机实例镜像名称。
  elastic_cloud_phones.[N].image_version
    string    云手机实例镜像版本。
  elastic_cloud_phones.[N].addresses.[N].private_ip
    string    云手机实例的内网IPv4地址。
  elastic_cloud_phones.[N].addresses.[N].public_ip
    string    云手机实例的公网IP。
  elastic_cloud_phones.[N].addresses.[N].private_ipv6
    string    云手机实例的IPv6地址。
  elastic_cloud_phones.[N].status
    string    云手机实例状态。
  elastic_cloud_phones.[N].freeze_infos.[N].freeze_reason
    string    冻结原因
  elastic_cloud_phones.[N].freeze_infos.[N].releasable
    boolean    冻结后是否允许租户释放
  elastic_cloud_phones.[N].availability_zone
    string    云手机实例所在的可用区。如上海一可用区1为cn-east-3a。
  elastic_cloud_phones.[N].market_info.product_id
    string    产品ID，不超过64个字节。
  elastic_cloud_phones.[N].market_info.order_id
    string    订单ID，不超过64个字节。
  elastic_cloud_phones.[N].market_info.charging_mode
    string    计费类型。 prePaid-预付费，即包年包月； postPaid-后付费，即按需付费；
  elastic_cloud_phones.[N].enterprise_project_id
    string    云手机实例所属企业项目ID。
  elastic_cloud_phones.[N].tags.[N].key
    string    键。
  elastic_cloud_phones.[N].tags.[N].value
    string    值。
  elastic_cloud_phones.[N].create_time
    string    创建时间， 时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  elastic_cloud_phones.[N].update_time
    string    更新时间， 时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  page_info.next_marker
    string    返回下一页查询地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"request_id\": \"6a63a18b8bab40ffb71ebd9cb80d0085\",\n  \"count\": 1,\n  \"elastic_cloud_phones\": [\n    {\n      \"name\": \"mobile-0001\",\n      \"id\": \"ad37e9e0-6789-4f0f-9821-688f826459ab\",\n      \"model_name\": \"AOSP-1U4G15G-001\",\n      \"keypair_name\": \"keypair01\",\n      \"image_id\": \"6a1cd800-2702-4f53-9bde-d8c4944e7fea\",\n      \"image_name\": \"Huawei Cloud Android 14.0.0.1xx 64bit\",\n      \"image_version\": \"Android 14\",\n      \"addresses\": [\n        {\n          \"private_ip\": \"192.168.0.62\",\n          \"private_ipv6\": \"\",\n          \"public_ip\": \"10.246.175.190\"\n        }\n      ],\n      \"status\": \"RUNNING\",\n      \"freeze_infos\": [\n        {\n          \"freeze_reason\": \"xxxxxx\",\n          \"releasable\": true\n        }\n      ],\n      \"availability_zone\": \"xxxxxx\",\n      \"market_info\": {\n        \"order_id\": \"CS1710111105S8IPB\",\n        \"product_id\": \"00301-25217-0--0\",\n        \"charging_mode\": \"prePaid\"\n      },\n      \"enterprise_project_id\": \"0\",\n      \"create_time\": \"2017-10-10T00:00:00Z\",\n      \"update_time\": \"2018-10-10T00:00:00Z\"\n    }\n  ],\n  \"page_info\": {\n    \"next_marker\": \"xxxxxxxxxxxxxxxxxxxxxxxxxx\"\n  }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
