# ListSecurityProfiles

接口说明：应用服务器调用该接口查询安全态势感知配置列表。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/security-profiles`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
    **取值范围**：1-50的整数，默认值为10。
  --marker
    optional    string    query    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
    **取值范围**：长度为24的十六进制字符串，默认值为ffffffffffffffffffffffff。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
    **取值范围**：0-500的整数，默认为0。
  --security_type
    optional    string    query    **参数说明**：具体安全态势感知配置项名称。
  --target_id
    optional    string    query    **参数说明**：绑定资源ID。必须配合target_type一起使用，target_type为PRODUCT时，target_id格式为:资源空间ID:产品ID
  --target_type
    optional    string    query    **参数说明**：绑定资源类型，当前仅支持产品。
```

## 请求示例

1. 执行 `hcloud IoTDA ListSecurityProfiles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListSecurityProfiles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "security_type": "value",
    "target_id": "value",
    "target_type": "value"
  }
}
```

```bash
hcloud IoTDA ListSecurityProfiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_profiles.[N].profile_id
    string    安全态势感知配置id
  security_profiles.[N].security_type
    string    安全态势感知配置类型
  security_profiles.[N].alarm_level
    string    安全态势感知告警级别，CRITICAL：严重告警，MAJOR：重要告警，MINOR：一般告警
  security_profiles.[N].security_level
    string    安全态势感知项所属安全风险级别；BASIC_SECURITY：基础安全，ADVANCE_SECURITY：高级安全，ULTIMATE_SECURITY：极致安全
  security_profiles.[N].enable
    boolean    安全态势感知项是否开启
  security_profiles.[N].profile.[N].key
    string    安全态势感知项配置值名称
  security_profiles.[N].profile.[N].value
    object    安全态势感知项配置值，数据格式参考创建安全态势感知接口说明
  security_profiles.[N].profile_targets.target_type
    string    安全态势感知配置绑定的对象，目前仅支持PRODUCT产品级别，仅对设备级别的安全态势感知项生效。
  security_profiles.[N].profile_targets.target_ids.[N]
    array<string>    绑定对象id列表，target_type为PRODUCT时，由于产品ID在不同资源空间下可以重复，target_id格式为：资源空间ID:产品ID；资源空间ID与产品ID使用冒号拼接而成。
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  },
  "security_profiles": [
    {
      "alarm_level": "CRITICAL",
      "enable": true,
      "profile": [
        {
          "key": "memory_threshold",
          "value": 80
        }
      ],
      "profile_id": "04ed32dc1b0025b52fe3c01a27c2babc",
      "profile_targets": {
        "target_ids": [
          "1d7616926636486cb05120018018cafc:67443bd4ad7db3647deb4f7a"
        ],
        "target_type": "PRODUCT"
      },
      "security_level": "BASIC_SECURITY",
      "security_type": "DEVICE_MEMORY_CHECK"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
