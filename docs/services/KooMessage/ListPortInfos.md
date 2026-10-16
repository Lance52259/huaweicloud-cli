# ListPortInfos

支持查询通道号列表和通道号绑定信息。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim-sa/ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    optional    string    query    结束时间。格式为：yyyy-MM-ddTHH:mm:ssZ。
  --is_bind
    optional    integer    query    绑定状态。
    - 0：未绑定
    - 1：已绑定
    
    > - type=0时，此字段作为过滤条件
    > - type=1时，不作为过滤条件
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --port
    optional    string    query    通道号。
  --port_type
    optional    integer    query    通道号类型。
    - 1：普通
    - 3：前缀号段 
    - 5：后缀号段
  --pub_name
    optional    string    query    服务号名称。
    
    > - type=1时，此字段作为过滤条件
    > - type=0时，不作为过滤条件
  --sign_search
    optional    string    query    单个通道号签名。
    
    > 不支持多个签名查询，支持模糊搜索。长度要求0-18。
  --start_time
    optional    string    query    开始时间。格式为：yyyy-MM-ddTHH:mm:ssZ。
  --type
    optional    integer    query    操作类型。
    - 0：查询通道号列表
    - 1：查询绑定关系列表
```

## 请求示例

1. 执行 `hcloud KooMessage ListPortInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListPortInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "end_time": "value",
    "is_bind": 1,
    "limit": 1,
    "offset": 1,
    "port": "value",
    "port_type": 1,
    "pub_name": "value",
    "sign_search": "value",
    "start_time": "value",
    "type": 1
  }
}
```

```bash
hcloud KooMessage ListPortInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  data.page_info.limit
    integer    每页显示的条目数量。
  data.page_info.total
    integer    总量。
  data.data.[N].id
    string    主键ID。
  data.data.[N].create_time
    string    创建时间，格式：yyyy-MM-ddTHH:mm:ssZ。
  data.data.[N].pub_id
    string    服务号ID，在通道号列表显示为null。
  data.data.[N].port
    string    通道号。
  data.data.[N].sign.[N]
    array<string>    签名数组。
    
    - 查询通道号列表时，该项为通道号签名列表
    
    - 查询绑定关系时，该项为通道号绑定签名列表
  data.data.[N].authorization_files.{*}
    string    授权证明图片，key是上传的图片ID，value是图片对应的URL。
  data.data.[N].pub_name
    string    服务号名称，查询通道号列表时该项为null。
  data.data.[N].port_type
    integer    通道号类型。
    - 1：普通
    - 3：前缀号段
    - 5：后缀号段
  data.data.[N].sign_check
    integer    是否需要校验。
    
    - 0：不校验
    - 1：校验签名
  data.data.[N].province
    string    未绑定服务号时该项为null。
  data.data.[N].is_bind
    integer    是否绑定。
    
    - 0: 未绑定
    - 1: 绑定
  data.data.[N].pub_list.[N].pub_name
    string    服务号名称。
  data.data.[N].pub_list.[N].pub_reference
    string    服务号备注。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data": [
      {
        "authorization_files": {
          "3d214a61672846f88ad77597f935cccc": "AimSauploadService/272957b708ac4891a6d5282ccd2175cccc.png"
        },
        "create_time": "2022-08-05T01:45:05Z",
        "id": "a67928a301364aa38d8cf6f08242cccc",
        "port": "8822053111111",
        "port_type": 1,
        "sign": [
          "华为云KooMessage"
        ],
        "sign_check": 0
      },
      {
        "authorization_files": {
          "37fd9a91d5bb4457aae5dd431676cccc": "AimSauploadService/62dcfe64c95b4635bef2ef76a72bcccc测试3.PNG"
        },
        "create_time": "2022-08-04T09:27:29Z",
        "id": "fce3da488355458f80ba5407e3c1cccc",
        "port": "8822053112222",
        "port_type": 1,
        "sign": [
          "0804测试测试"
        ],
        "sign_check": 1
      }
    ],
    "page_info": {
      "limit": 2,
      "offset": 0,
      "total": 8
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
