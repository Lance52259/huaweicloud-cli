# ListInternetBandwidthLimits

查询全域公网带宽限制列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/internet-bandwidth-limits`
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
  --charge_mode
    optional    array    query    根据计费模式过滤
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
  --sort_dir
    optional    array    query    排序的方向，倒序或者正序
  --sort_key
    optional    array    query    按照sort_key指定的字段排序
  --type
    optional    string    query    根据全域公网带宽类型过滤
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListInternetBandwidthLimits --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListInternetBandwidthLimits --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "charge_mode": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListInternetBandwidthLimits --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  internet_bandwidth_limits.[N].id
    string    全域公网带宽限制的ID
  internet_bandwidth_limits.[N].charge_mode
    string    全域公网带宽的计费模式
  internet_bandwidth_limits.[N].min_size
    integer    该类型全域公网带宽可购买的最小size
  internet_bandwidth_limits.[N].ext_limit
    string    附属信息
  internet_bandwidth_limits.[N].ext_limit.min_ingress_size
    integer    入网全域公网带宽的最小size
  internet_bandwidth_limits.[N].ext_limit.max_ingress_size
    integer    入网全域公网带宽的最大size
  internet_bandwidth_limits.[N].ext_limit.ratio_95peak
    integer    增强95保底率
  internet_bandwidth_limits.[N].max_size
    integer    该类型全域公网带宽可购买的最大size
  internet_bandwidth_limits.[N].type
    string    全域公网带宽类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "internet_bandwidth_limits": [
    {
      "charge_mode": "95peak_guar",
      "ext_limit": {
        "max_ingress_size": 2000,
        "min_ingress_size": 100,
        "ratio_95peak": 0
      },
      "id": "97320d4e-d260-4191-a033-59897cd58e4d",
      "max_size": 2000,
      "min_size": 100,
      "type": "standard"
    },
    {
      "charge_mode": "traffic",
      "ext_limit": null,
      "id": "e22cf02e-882d-41ec-8816-60e550ca4233",
      "max_size": 2000,
      "min_size": 1,
      "type": "standard"
    },
    {
      "charge_mode": "bandwidth",
      "ext_limit": null,
      "id": "6f5283ce-c6c5-4d1b-b627-1d4555231a70",
      "max_size": 2000,
      "min_size": 1,
      "type": "ccc"
    }
  ],
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
