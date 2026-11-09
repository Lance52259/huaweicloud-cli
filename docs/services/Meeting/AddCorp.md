# AddCorp

创建企业，默认管理员及分配资源。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/dcs/sp/corp`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --adminInfo.account
    required    string    body    用户帐号，帐号只能包含大小写字母、数字、_、-、.、@符号，不能为纯数字和@后面带.号。
  --adminInfo.name
    required    string    body    名称。
  --adminInfo.pwd
    required    string    body    若携带则以前台携带为准，否则后台默认生成,密码必须满足:
    * 6-32位
    * 不能和帐号的正序和倒序一致
    * 至少包含两种字符类型：小写字母、大写字母、数字、特殊字符（` ~ ! @ # $ % ^ & * ( ) - _ = + \ | [ { } ] ; : \" ,' < . > / ?
  --basicInfo.name
    required    string    body    企业名称，格式必须满足^[^#%&'+;<>=\"'？?\\\\……/]*$。
  --adminInfo.country
    optional    string    body    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  --adminInfo.email
    optional    string    body    邮箱，管理员手机和邮箱必填其一，否则无法重置密码。如果企业短信开关关闭，则邮箱必填。格式必须满足(^$|^[\\w-+]+(\\.[\\w-+]+)*@[\\w-]+(\\.[\\w-]+)*(\\.[\\w-]{1,})$)。
  --adminInfo.phone
    optional    string    body    手机号，必须加上国家码，例如中国大陆手机+86xxxxxxx，当填写手机号时 “country”参数必填,手机格式必须满足(^$|^[+]?[0-9]+$)。
  --basicInfo.address
    optional    string    body    地址。
  --basicInfo.country
    optional    string    body    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  --basicInfo.description
    optional    string    body    备注。
  --basicInfo.domain
    optional    string    body    企业域名。
  --basicInfo.email
    optional    string    body    邮箱地址,格式必须满足(^$|^[\\w-+]+(\\.[\\w-+]+)*@[\\w-]+(\\.[\\w-]+)*(\\.[\\w-]{1,})$)。
  --basicInfo.fax
    optional    string    body    传真号码,格式必须满足(^$|^[+]?[0-9]+$)。
  --basicInfo.language
    optional    string    body    企业提示音语言设置,zh-CN或en-US。
  --basicInfo.phone
    optional    string    body    手机号，必须加上国家码，例如中国大陆手机+86xxxxxxx，当填写手机号时， “country”参数必填,手机格式必须满足(^$|^[+]?[0-9]+$)。
  --basicInfo.spId
    optional    string    body    企业归属的SP ID。仅在查询时返回。
  --basicInfo.timeZoneId
    optional    string    body    时区Id设置,例如北京东8区timeZoneId值为56,时区Id和时区的对应关系请参考: [[时区表](https://support.huaweicloud.com/api-meeting/meeting_21_0110.html)](tag:hws)[[时区表](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0110.html)](tag:hk) 。
  --groupId
    optional    string    body    媒体接入（包括SBC和MCU）分组id，可通过[[SP管理员查询资源信息](https://support.huaweicloud.com/api-meeting/meeting_21_1537.html)](tag:hws)[[SP管理员查询资源信息](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_1537.html)](tag:hk)接口查询获取。
  --propertyInfo.[N].propertyKey
    optional    string    body    配置项key。
    开通本地录制功能，参数填写：enableClientRecord。
  --propertyInfo.[N].propertyValue
    optional    string    body    配置项值。
    开通本地录制功能，参数填写：true。
  --resInfo.resource.[N].count
    optional    integer    body    资源数量。
  --resInfo.resource.[N].expireDate
    optional    integer    body    到期时间,utc时间戳。
  --resInfo.resource.[N].id
    optional    string    body    资源标识，不携带则后台自动生成。
  --resInfo.resource.[N].type
    optional    string    body    资源类型。
    - VMR        - 云会议室
    - CONF_CALL  - 会议并发数
    - HARD_1080P - 1080P硬终端
    - HARD_720P  - 720P硬终端
    - SOFT       - 软终端用户数
    - ROOM       - 大屏软终端
    - LIVE       - 直播推流
    - RECORD     - 录播空间
    - HARD_THIRD_PARTY - 第三方硬终端帐号
    - HUAWEI_VISION -智慧屏
    - IDEA_HUB   - ideahub
  --resInfo.resource.[N].typeId
    optional    string    body    类型标识，比如资源类型为vmr，vmr又分为5方，10方等，该参数为vmrPkgId，用来区分子类别，详见如下：
    - vmr10:ff808081699b56d40169c410d5080179
    - vmr50:ff808081699b56cb0169c411a0980152
    - vmr100:ff808081699b56cb0169c41167850151
    - vmr200:ff808081699b56d40169c410913d0178
    - vmr25:ff808081699b56d40169c4111fe5017a
    - vmr300:ff8080816b9ec3ab016bdff237962e83
    - vmr400:ff8080816b9ec475016bdff37efc279f
    - vmr500:ff8080816b9ec3ab016bdff338542e84
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting AddCorp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting AddCorp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "adminInfo": {
      "account": "zhangsan@corp",
      "country": "chinaPR",
      "email": "zhangsan@huawei.com",
      "name": "zhangsan",
      "phone": "+86191****9092",
      "pwd": "Qdjtufjwr4$4"
    },
    "basicInfo": {
      "address": "浙江杭州",
      "country": "chinaPR",
      "description": "description",
      "domain": "huawei.com",
      "email": "zhangsan@huawei.com",
      "fax": "+123456789",
      "language": "zh-CN",
      "name": "华为技术有限公司",
      "phone": "+86191****9092",
      "spId": "string",
      "timeZoneId": "56"
    },
    "groupId": "string",
    "propertyInfo": [
      {
        "propertyKey": "string",
        "propertyValue": "string"
      }
    ],
    "resInfo": {
      "resource": [
        {
          "count": 10,
          "expireDate": 2549030400000,
          "id": "ff108081699b36cd0119c411a0980153",
          "type": "VMR",
          "typeId": "ff808081699b56cb0169c411a0980152"
        }
      ]
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting AddCorp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  value
    string    返回结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "value": "629688973"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
