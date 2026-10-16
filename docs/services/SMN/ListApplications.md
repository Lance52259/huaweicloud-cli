# ListApplications

查询应用平台列表。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/applications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询的数量限制。
    
    取值范围：1~100，取值一般为10，20，50。功能说明：每页返回的资源个数。默认值为100。
  --name
    optional    string    query    检索应用名称。
    
    支持后向模糊匹配，长度不得超过64个字符，只能包含英文字母、下划线和数字。
  --offset
    optional    integer    query    偏移量。
    
    偏移量为一个大于0小于资源总个数的整数，表示查询该偏移量后面的所有的资源，默认值为0。
  --platform
    optional    string    query    应用平台。
    
    目前仅支持HMS、APNS、APNS_SANDBOX。
    
    HMS是为开发者提供的消息推送平台。
    
    APNS和APNS_SANDBOX是用于推送iOS消息的服务平台。
```

## 请求示例

1. 执行 `hcloud SMN ListApplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN ListApplications --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "platform": "value"
  }
}
```

```bash
hcloud SMN ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  application_count
    integer    返回的Application个数。该参数不受offset和limit影响，即返回的是您账户下所有的Application个数。
  applications.[N].name
    string    创建application的名字。
  applications.[N].platform
    string    应用平台。
  applications.[N].create_time
    string    创建application的时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  applications.[N].application_urn
    string    Application的唯一资源标识。
  applications.[N].application_id
    string    Application的唯一标识ID。
  applications.[N].enabled
    string    应用平台是否启用。
  applications.[N].apple_certificate_expiration_date
    string    苹果证书过期时间APNS、APNS_SANDBOX平台特有属性时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_count": 2,
  "applications": [
    {
      "apple_certificate_expiration_date": "2018-03-09T12:21:40Z",
      "application_id": "b1b8643dc12b4g77ad6e35a16003119b",
      "application_urn": "urn:smn:regionId:429ffced18074da0938112f2c362b935:app-APNS-application_name001",
      "create_time": "2018-02-08T08:30:16Z",
      "enabled": "true",
      "name": "application_name001",
      "platform": "APNS"
    },
    {
      "apple_certificate_expiration_date": "2018-03-09T12:21:40Z",
      "application_id": "a3a4643dc12b4g77ad6e35a16002558c",
      "application_urn": "urn:smn:regionId:429ffced18074da0938112f2c362b935:app-APNS-application_name002",
      "create_time": "2018-01-11T12:58:58Z",
      "enabled": "true",
      "name": "application_name002",
      "platform": "APNS"
    }
  ],
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
