# CountGlobalEips

查询全域弹性公网IP个数

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eips/count`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud GEIP CountGlobalEips --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP CountGlobalEips --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud GEIP CountGlobalEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
