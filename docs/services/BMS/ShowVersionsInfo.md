# ShowVersionsInfo

查询裸金属服务器当前所有可用的API版本

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud BMS ShowVersionsInfo --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    API版本ID
  versions.[N].links.[N].href
    string    API的url地址
  versions.[N].links.[N].rel
    string    API的url地址依赖
  versions.[N].min_version
    string    API支持的最小微版本号
  versions.[N].status
    string    这个是API版本的状态。可以是：CURRENT这是使用的API的首选版本；SUPPORTED：这是一个较老的，但仍然支持的API版本；DEPRECATED：一个被废弃的API版本，该版本将被删除
  versions.[N].version
    string    API支持的最大微版本号
  versions.[N].updated
    string    API版本发布时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v1",
      "links": [
        {
          "href": "http://bms.cn-north-1.myhuaweicloud.com/v1/",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2018-09-30T00:00:00Z",
      "version": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
