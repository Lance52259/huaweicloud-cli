# KeystoneListRegions

该接口可以用于查询区域列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/regions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IAM KeystoneListRegions/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.self
    string    资源链接地址。
  links.previous
    string    前一邻接资源链接地址。
  links.next
    string    后一邻接资源链接地址。
  regions.[N].description
    string    区域描述信息。
  regions.[N].parent_region_id
    string    null.
  regions.[N].links.self
    string    资源链接地址。
  regions.[N].locales.zh-cn
    string    区域的中文名称。
  regions.[N].locales.en-us
    string    区域的英文名称。
  regions.[N].locales.pt-br
    string    区域的葡萄牙语名称。
  regions.[N].locales.es-us
    string    区域的美国西班牙语名称。
  regions.[N].locales.es-es
    string    区域的西班牙语名称。
  regions.[N].id
    string    区域ID。
  regions.[N].type
    string    区域类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/regions"
  },
  "regions": [
    {
      "description": "",
      "id": "cn-north-1",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/regions/cn-north-1"
      },
      "locales": {
        "en-us": "CN North-Beijing1",
        "zh-cn": "华北-北京一"
      },
      "parent_region_id": null,
      "type": "public"
    },
    {
      "description": "",
      "id": "la-south-2",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/regions/la-south-2"
      },
      "locales": {
        "en-us": "LA-Santiago",
        "es-es": "LA-Santiago",
        "es-us": "AL-Santiago de Chile1",
        "pt-br": "AL-Santiago",
        "zh-cn": "拉美-圣地亚哥"
      },
      "parent_region_id": null,
      "type": "public"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
