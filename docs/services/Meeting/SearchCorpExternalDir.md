# SearchCorpExternalDir

企业用户（含管理员）通过该接口查询该企业的外部联系人或者个人外部联系人。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/abs/external-contacts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页的数据。
    默认值：0。
  --searchKey
    optional    string    query    搜索条件。支持名称、手机、邮箱模糊搜索。
  --searchScope
    optional    string    query    搜索范围。默认值为ALL。
    * PERSONAL - 查询个人外部联系人
    * CORP - 查询企业外部联系人
    * ALL - 查询所有外部联系人
```

## 请求示例

1. 执行 `hcloud Meeting SearchCorpExternalDir --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchCorpExternalDir --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "searchScope": "value"
  }
}
```

```bash
hcloud Meeting SearchCorpExternalDir --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    页面起始页，从0开始。
  limit
    integer    每页显示的条目数量。
    默认值：10。
  count
    integer    总数量。
  data.[N]
    array<string>    外部联系人信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "address": null,
      "corpName": null,
      "country": "chinaPR",
      "customNumber": null,
      "deptName": null,
      "email": "lishi@example.com",
      "id": "af4aaae4b29d45649e3c61f48ee2f64b",
      "name": "李四",
      "otherNumber": "",
      "otherNumberCountry": "",
      "phone": "+8613575450611",
      "position": null,
      "remarks": null,
      "type": "CORP",
      "updateTime": 1665994358499
    }
  ],
  "limit": 5,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
