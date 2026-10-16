# ListNameServers

查询名称服务器列表

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2/nameservers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --region
    optional    string    query    待查询的region ID。
    当查询公网的名称服务器时，此处不填。
    搜索模式精确搜索。
    默认值为空。
  --type
    optional    string    query    待查询名称服务器的类型。
    取值范围: public, private。
    如果为空，表示查询所有类型的名称服务器。
    如果为public，表示查询公网的名称服务器。
    如果为private，表示查询内网的名称服务器。
    搜索模式精确搜索。
    默认值为空。
```

## 请求示例

```bash
hcloud DNS ListNameServers --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nameservers.[N].type
    string    待查询名称服务器的类型。  取值范围: public, private。  如果为空，表示查询所有类型的名称服务器。
    如果为public，表示查询公网的名称服务器。  如果为private，表示查询内网的名称服务器。
  nameservers.[N].region
    string    待查询的region ID。  当查询公网的名称服务器时，此处不填。
  nameservers.[N].ns_records.[N].hostname
    string    主机名。  当为内网名称服务器时，此值为空。
  nameservers.[N].ns_records.[N].address
    string    名称服务器地址。  当为公网名称服务器时，此值为空。
  nameservers.[N].ns_records.[N].priority
    integer    优先级。  示例：  如果priority的值为“1”，表示会第一个采用该域名服务器进行解析。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nameservers": [
    {
      "ns_records": [
        {
          "hostname": "ns1.huawei.com.",
          "priority": 1
        },
        {
          "hostname": "ns2.huawei.com.",
          "priority": 2
        }
      ],
      "region": null,
      "type": "public"
    },
    {
      "ns_records": [
        {
          "address": "100.125.1.0",
          "priority": 1
        },
        {
          "address": "100.125.1.1",
          "priority": 2
        }
      ],
      "region": "xxx",
      "type": "private"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
