# UpdateCorp

修改企业，若任一参数为null或者不携带则不修改。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/dcs/sp/corp/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --id
    required    string    path    企业id。
  --adminInfo.country
    optional    string    body    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  --adminInfo.email
    optional    string    body    邮箱地址。
  --adminInfo.name
    optional    string    body    名称。
  --adminInfo.phone
    optional    string    body    手机号，必须加上国家码，例如中国大陆手机+86xxxxxxx，当填写手机号时 “country”参数必填。
  --basicInfo.address
    optional    string    body    地址。
  --basicInfo.country
    optional    string    body    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  --basicInfo.description
    optional    string    body    备注。
  --basicInfo.email
    optional    string    body    邮箱地址,格式必须满足(^$|^[\\w-+]+(\\.[\\w-+]+)*@[\\w-]+(\\.[\\w-]+)*(\\.[\\w-]{1,})$)。
  --basicInfo.fax
    optional    string    body    传真号码,格式必须满足(^$|^[+]?[0-9]+$)。
  --basicInfo.name
    optional    string    body    企业名称，格式必须满足^[^#%&'+;<>=\"'？?\\\\……/]*$。
  --basicInfo.phone
    optional    string    body    手机号，必须加上国家码，例如中国大陆手机+86xxxxxxx，当填写手机号时“country”参数必填，手机格式必须满足(^$|^[+]?[0-9]+$)。
  --groupId
    optional    string    body    媒体接入（包括SBC和MCU）分组id，可通过[[SP管理员查询资源信息](https://support.huaweicloud.com/api-meeting/meeting_21_1537.html)](tag:hws)[[SP管理员查询资源信息](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_1537.html)](tag:hk)接口查询获取。
  --propertyInfo.[N].propertyKey
    optional    string    body    配置项key。
    开通本地录制功能，参数填写：enableClientRecord。
  --propertyInfo.[N].propertyValue
    optional    string    body    配置项值。
    开通本地录制功能，参数填写：true。
```

## 请求示例

1. 执行 `hcloud Meeting UpdateCorp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateCorp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "adminInfo": {
      "country": "value",
      "email": "value",
      "name": "value",
      "phone": "value"
    },
    "basicInfo": {
      "address": "value",
      "country": "value",
      "description": "value",
      "email": "value",
      "fax": "value",
      "name": "value",
      "phone": "value"
    },
    "groupId": "value",
    "propertyInfo": [
      {
        "propertyKey": "value",
        "propertyValue": "value"
      }
    ]
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud Meeting UpdateCorp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
