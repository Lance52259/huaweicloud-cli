# ListServerCertificate

应用服务器可调用此接口在物联网平台上获取服务器证书列表

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/server-certificates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    **参数说明**：Sp用户Token。通过调用IoBPS服务获取SP用户Token。
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为1-50的整数。
  --marker
    optional    string    query    上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
  --offset
    optional    integer    query    表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
```

## 请求示例

1. 执行 `hcloud IoTDA ListServerCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListServerCertificate --skeleton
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
    "offset": 1
  }
}
```

```bash
hcloud IoTDA ListServerCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  server_certificates.[N].server_certificate_id
    string    唯一标识ID
  server_certificates.[N].common_name
    string    **参数说明**：证书通用名
  server_certificates.[N].effective_date
    string    证书生效日期。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  server_certificates.[N].expiry_date
    string    证书失效日期。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  server_certificates.[N].certificate_owner
    string    证书所有者。
  server_certificates.[N].certificate_issuer
    string    证书颁发者。
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "certificate_issuer": "CN=Huawei Cloud Core Network Product CA, O=Huawei, C=CN",
  "certificate_owner": "CN=Huawei Cloud Core Network Product CA, O=Huawei, C=CN",
  "common_name": "iotda",
  "effective_date": "20251212T121212Z",
  "expiry_date": "20301212T121212Z",
  "server_certificate_id": "60f8c49169d4840337930a4b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
