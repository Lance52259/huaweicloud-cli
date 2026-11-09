# UpdateCorp

修改企业，若任一参数为null或者不携带则不修改。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/dcs/sp/corp/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting UpdateCorp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateCorp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "adminInfo": {
      "country": "chinaPR",
      "email": "zhangsan@huawei.com",
      "name": "zhangsan",
      "phone": "+86191****9092"
    },
    "basicInfo": {
      "address": "浙江杭州",
      "country": "chinaPR",
      "description": "description",
      "email": "zhangsan@huawei.com",
      "fax": "+123456789",
      "name": "华为技术有限公司",
      "phone": "+86191****9092"
    },
    "groupId": "string",
    "propertyInfo": [
      {
        "propertyKey": "string",
        "propertyValue": "string"
      }
    ]
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting UpdateCorp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
