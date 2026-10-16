# ListSignatureKeys

查询所有签名密钥的信息。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/signs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    optional    string    query    签名密钥编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --name
    optional    string    query    签名密钥名称
  --offset
    optional    integer    query    页码，默认值：1
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，目前仅支持name
```

## 请求示例

1. 执行 `hcloud APIG ListSignatureKeys/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListSignatureKeys/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

```bash
hcloud APIG ListSignatureKeys/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的签名密钥的数量
  signs.[N].sign_secret
    string    签名密钥的密钥
  signs.[N].update_time
    string    更新时间
  signs.[N].create_time
    string    创建时间
  signs.[N].name
    string    签名密钥的名称
  signs.[N].id
    string    签名密钥的编号
  signs.[N].sign_key
    string    签名密钥的key
  signs.[N].bind_num
    integer    绑定的API数量
  size
    integer    本次返回的列表长度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "signs": [
    {
      "create_time": "2018-02-06T12:17:36Z",
      "id": "3a793b65a9034bdfae08924f149bfb4a",
      "name": "signature01",
      "sign_key": "abcd_123456789789",
      "sign_secret": "abc******ddf",
      "update_time": "2018-02-07T02:00:27.964766Z"
    },
    {
      "create_time": "2018-02-06T11:53:08Z",
      "id": "51ce490901f4411fa54eb06d33bd7218",
      "name": "sada",
      "sign_key": "asdasdasdasdadddssasdfdsaf",
      "sign_secret": "abc******sda",
      "update_time": "2018-02-06T11:53:08Z"
    }
  ],
  "size": 2,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
