# CountGlobalEips

查询全域弹性公网IP个数

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eips/count`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --access_site.[N]
    optional    array<string>    query    -
  --associate_instance_info.instance_id.[N]
    optional    array<string>    query    -
  --associate_instance_info.instance_site.[N]
    optional    array<string>    query    -
  --associate_instance_info.instance_type.[N]
    optional    array<string>    query    -
  --associate_instance_info.project_id.[N]
    optional    array<string>    query    -
  --associate_instance_info.public_border_group.[N]
    optional    array<string>    query    -
  --associate_instance_info.region.[N]
    optional    array<string>    query    -
  --enterprise_project_id.[N]
    optional    array<string>    query    -
  --freezen.[N]
    optional    array<boolean>    query    -
  --gcb_bandwidth_is_null.[N]
    optional    array<boolean>    query    -
  --geip_pool_name.[N]
    optional    array<string>    query    -
  --id.[N]
    optional    array<string>    query    -
  --internet_bandwidth_id.[N]
    optional    array<string>    query    -
  --internet_bandwidth_is_null.[N]
    optional    array<boolean>    query    -
  --ip_address.[N]
    optional    array<string>    query    -
  --ip_version.[N]
    optional    array<integer>    query    -
  --ipv6_address.[N]
    optional    array<string>    query    -
  --isp.[N]
    optional    array<string>    query    -
  --name.[N]
    optional    array<string>    query    -
  --name_like
    optional    string    query    -
  --polluted.[N]
    optional    array<boolean>    query    -
  --status.[N]
    optional    array<string>    query    -
  --tags.[N]
    optional    array<string>    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP CountGlobalEips --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP CountGlobalEips --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "access_site.[N]": [
      "value1"
    ],
    "associate_instance_info.instance_id.[N]": [
      "value1"
    ],
    "associate_instance_info.instance_site.[N]": [
      "value1"
    ],
    "associate_instance_info.instance_type.[N]": [
      "value1"
    ],
    "associate_instance_info.project_id.[N]": [
      "value1"
    ],
    "associate_instance_info.public_border_group.[N]": [
      "value1"
    ],
    "associate_instance_info.region.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "freezen.[N]": [
      "value1"
    ],
    "gcb_bandwidth_is_null.[N]": [
      "value1"
    ],
    "geip_pool_name.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "internet_bandwidth_id.[N]": [
      "value1"
    ],
    "internet_bandwidth_is_null.[N]": [
      "value1"
    ],
    "ip_address.[N]": [
      "value1"
    ],
    "ip_version.[N]": [
      "value1"
    ],
    "ipv6_address.[N]": [
      "value1"
    ],
    "isp.[N]": [
      "value1"
    ],
    "name.[N]": [
      "value1"
    ],
    "name_like": "value",
    "polluted.[N]": [
      "value1"
    ],
    "status.[N]": [
      "value1"
    ],
    "tags.[N]": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP CountGlobalEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip": {
    "count": 2
  },
  "request_id": "d21a6efb63989543dc5f694bf2f6b095"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
