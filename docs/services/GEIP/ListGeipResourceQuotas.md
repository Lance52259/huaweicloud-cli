# ListGeipResourceQuotas

查询租户全域弹性公网IP配额

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/quotas`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --type
    optional    array    query    根据类型过滤
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListGeipResourceQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListGeipResourceQuotas --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "page_reverse": true,
    "type": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListGeipResourceQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  quotas
    object    请求成功返回的配额列表
  quotas.resources.[N].type
    string    配额类型
  quotas.resources.[N].used
    integer    已使用配额
  quotas.resources.[N].quota
    integer    总配额数
  quotas.resources.[N].min
    integer    最小配额值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "min": 0,
        "quota": 200,
        "type": "geip",
        "used": 3
      },
      {
        "min": 0,
        "quota": 50,
        "type": "geip_segment",
        "used": 1
      },
      {
        "min": 0,
        "quota": 20,
        "type": "internetBandwidth",
        "used": 3
      },
      {
        "min": 0,
        "quota": 5,
        "type": "internetBandwidthIP",
        "used": 1
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
