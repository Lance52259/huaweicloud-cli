# ListCertificates

应用服务器可调用此接口在物联网平台获取设备CA证书列表

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/certificates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --Stage-Auth-Token
    optional    string    header    Stage用户的Token, 仅提供给IoStage服务使用
  --app_id
    optional    string    query    资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，可以携带该参数查询指定资源空间下的证书列表，不携带该参数则会查询该用户下所有证书列表。
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为1-50的整数。
  --marker
    optional    string    query    上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
  --offset
    optional    integer    query    表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
```

## 请求示例

1. 执行 `hcloud IoTDA ListCertificates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListCertificates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1
  }
}
```

```bash
hcloud IoTDA ListCertificates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificates.[N].certificate_id
    string    CA证书ID，在上传CA证书时由平台分配的唯一标识。
  certificates.[N].cn_name
    string    CA证书CN名称。
  certificates.[N].owner
    string    CA证书所有者。
  certificates.[N].status
    boolean    CA证书验证状态。true代表证书已通过验证，可进行设备证书认证接入。false代表证书未通过验证。
  certificates.[N].verify_code
    string    CA证书验证码。
  certificates.[N].provision_enable
    boolean    是否开启自注册能力，当为true时该功能必须配合自注册模板使用，true：是，false：否。
  certificates.[N].template_id
    string    绑定的自注册模板ID。
  certificates.[N].ocsp_enable
    boolean    是否开启该CA证书下的设备证书OCSP校验，当为true且设备证书信息中包含OCSP url时则平台会校验证书的状态，当证书状态为revoked时平台会拒绝设备连接，true：开启，false：关闭。
  certificates.[N].ocsp_server_ca_id
    string    ocsp服务器端CA证书id，仅当ocsp服务器开启SSL时配置，平台使用该CA证书认证ocsp服务器。
  certificates.[N].ocsp_ssl_enable
    boolean    ocsp服务器是否开启SSL加密，开启后必须配置OCSP服务器CA证书。
  certificates.[N].create_date
    string    创建证书日期。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  certificates.[N].effective_date
    string    CA证书生效日期。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  certificates.[N].expiry_date
    string    CA证书失效日期。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificates": [
    {
      "certificate_id": "string",
      "cn_name": "string",
      "create_date": "20191212T121212Z",
      "effective_date": "20191212T121212Z",
      "expiry_date": "20221212T121212Z",
      "owner": "string",
      "provision_enable": true,
      "status": true,
      "template_id": "61c970ce2d63eb6ee655dbf0",
      "verify_code": "string"
    }
  ],
  "page": {
    "count": 100,
    "marker": "5c8f3d2d3df1f10d803adbda"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
